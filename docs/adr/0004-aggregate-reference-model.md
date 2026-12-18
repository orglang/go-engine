# ADR-0004: Модель Description, Execution и Evaluation aggregates

- **Статус:** Accepted
- **Дата:** 2026-11-22
- **Связано:** go-workspace#128, go-engine#188, go-workspace#122

## Контекст и область решения

Этот ADR фиксирует целевую доменную модель `proc` и `pool`: границы агрегатов, identity, revision, QN, отношения Type/Term и Execution. Текущая реализация и существующая схема БД не ограничивают целевую модель.

`proc` и `pool` — разные bounded contexts. У каждого собственные агрегаты, identity spaces, application services, порты и persistence adapters. Между контекстами нет общих агрегатов и cross-context references.

Изменения SDK не входят в scope. Конкретная схема хранения, миграции и persistence-механизмы этим ADR не определяются.

## 1. Description aggregate

В каждом bounded context существует Description aggregate root. Он объединяет:

- ноль или более Types;
- ноль или более Terms.

Type и Term — разные доменные сущности первого уровня со своими identity и контрактами. Они принадлежат одному Description aggregate, но не становятся взаимозаменяемыми. Description может содержать несколько независимых Provider Types и Terms; Terms не обязаны реализовывать один общий Provider Type.

Каждый Term реализует ровно один Provider Type. Provider Type может принадлежать той же или импортированной Description в пределах того же bounded context. Один Provider Type может иметь несколько Terms-реализаций. Description не обязан содержать Terms.

Description не имеет собственного QN и не имеет доменного `kind`. Descriptor registry не определяет отдельный вид Description.

### Identity

- `DescID` — identity Description aggregate root.
- `TypeID` — identity Type.
- `TermID` — identity Term.

Identity Description и принадлежащих ему сущностей различны. Type и Term сохраняют свои собственные IDs даже при общем Description root.

### Revision

`DescRN` — единственная revision наблюдаемого состояния Description aggregate и общая optimistic concurrency boundary для его мутаций.

Одна атомарная команда, меняющая наблюдаемое состояние Description, увеличивает `DescRN` ровно один раз. Это правило распространяется на:

- изменение Type expression и переключение текущего `ExprCK`;
- изменение Declaration или Definition Term;
- добавление принадлежащей Description сущности;
- переименование Type или Term;
- Retire Description.

Несколько внутренних записей одной команды не означают несколько increments. Технические изменения без наблюдаемого доменного изменения сами по себе не требуют increment.

Отдельные `TypeRN` и `TermRN` в целевой модели не вводятся. Команды с optimistic concurrency используют expected `DescRN`.

## 2. QN и единое пространство имён

QN принадлежит непосредственно Type или Term. Description собственного QN не имеет.

Внутри каждого bounded context существует одно общее пространство имён для QN всех Type и Term во всех Description. Поэтому:

- QN любого Type должен быть уникален среди QN всех Type и Terms этого контекста;
- QN любого Term должен быть уникален среди QN всех Terms и Types этого контекста;
- одинаковый QN у Type и Term также запрещён;
- `proc` и `pool` имеют независимые пространства имён.

QN — изменяемое человеко-понятное имя для поиска и внешнего обращения, а не identity. Type QN разрешается в `TypeID`, Term QN — в `TermID`. Типизированные resolver contracts сохраняются; единое пространство имён не требует общего неразмеченного reference type.

Переименование выполняется над Type или Term. Оно атомарно проверяет уникальность QN во всём bounded context, не меняет `TypeID`, `TermID` или `DescID` и увеличивает `DescRN` владельца ровно один раз.

Aliases и история прежних QN не входят в базовую модель.

## 3. Type expression и отношения Provider/Client

### Type expression

Type хранит ссылку на текущее expression state через `ExprCK`. Изменение Type создаёт новое expression state и переключает текущий `ExprCK`.

Полная история версий Type не входит в базовую модель. Старые expression states сохраняются, пока на них существуют действующие ссылки или иные зависимости. Удаление таких состояний должно соблюдать referential integrity; конкретные retention и garbage-collection правила относятся к последующему lifecycle/persistence design.

### Provider relationship

Provider — роль Type, контракт которого реализует Term.

- Каждый Term имеет ровно один Provider Type.
- Provider Type и реализующие его Terms могут принадлежать разным Description одного bounded context; для внешнего Provider Type требуется whole-Description import.
- Import задаёт локальный qualifier для всех Types и Terms исходной Description. Импорт не передаёт владение и не объединяет агрегаты.
- Ссылки на импортированные Types и Terms фиксируют конкретное immutable state через соответствующие identity и content keys; изменения исходной Description не перенаправляют ссылки автоматически.
- Один Provider Type может иметь несколько Terms-реализаций; разные Terms одного Description могут реализовывать разные Provider Types.
- Description может содержать Provider Types до появления Terms-реализаций.
- Изменение Provider Type допустимо, если все реализующие его Terms корректны в итоговом состоянии.
- Одна атомарная команда может изменить Provider Type и любое количество его Terms. Инварианты проверяются по итоговой композиции, а не по промежуточным состояниям.
- Backward compatibility с предыдущим состоянием Provider Type не требуется.

### Client relationship

Client — роль Type, контракт которого Term использует, но не реализует.

- Term может иметь ноль или более Client references.
- Client Type может находиться в той же или импортированной Description того же bounded context.
- Cross-bounded-context references запрещены.
- Client reference фиксирует конкретное состояние Type, а не `DescRN` всего Description.
- Последующие изменения Type не перенаправляют существующий Client reference автоматически.
- Один Type может использоваться несколькими Terms как Client.
- Один Term может использовать собственный Provider Type также и в роли Client; Provider и Client остаются разными отношениями.
- Client reference не передаёт владение Type и не объединяет Description aggregates.

Идентификатор Type state, на который ссылается Client, пока не выбран. `ExprCK` — кандидат, но не подтверждено, что он идентифицирует весь Type contract.

Открытыми остаются: возможность ссылаться на non-current Type state и правила его retention; явное обновление Client reference на новое состояние; возможность нескольких Client uses одного Type с разными pinned states.

## 4. Description lifecycle

Retire применяется ко всему Description aggregate:

- Description становится недоступен для нового использования.
- `DescID`, `TypeID`, `TermID`, данные и QN принадлежащих Type/Terms сохраняются.
- Retire является наблюдаемой мутацией и увеличивает `DescRN` один раз.
- QN остаются зарезервированными и не могут быть использованы повторно.

Физический Delete не является частью обычного lifecycle. Он допустим только при отсутствии зависимостей, нарушающих referential integrity. После физического удаления Description его QN могут быть использованы повторно.

## 5. Execution aggregate

Execution — отдельный aggregate root в каждом bounded context. Он не входит в Description.

### Identity и Evaluation

- `ExecID` идентифицирует Execution aggregate и его единственную Evaluation.
- В одном Execution существует ровно одна Evaluation; отдельный `EvaluationID` не вводится.
- `ExecRN` — revision Execution aggregate.
- Variables и channel bindings принадлежат Evaluation и адресуются через `ExecID`.
- Повторный запуск изменяет состояние той же Evaluation. Несколько Execution, retry history и run history базовой моделью не поддерживаются.

### Connection

Connection — сущность первого уровня внутри Execution aggregate, а не отдельный aggregate root и не часть Evaluation.

- Connection имеет собственный ID.
- Connection связывает Provider Execution и Client Execution.
- Connection принадлежит Provider Execution; Client endpoint является внешней ссылкой, а не совладельцем Connection.
- Ordered Acts принадлежат Connection и являются его записями, а не отдельными сущностями первого уровня.
- Мутации Connection выполняются через Provider Execution и используют expected revision Provider.
- У Connection нет независимой optimistic concurrency revision.
- Изменение только Connection не увеличивает revision Client Execution. Revision Client увеличивается, только если меняется его Evaluation.
- Изменения, затрагивающие несколько Executions, требуют явно заданной транзакционной стратегии и expected revisions соответствующих агрегатов. Наличие endpoint reference само по себе не означает совместного владения.

## 6. Архитектурные границы

- Core каждого bounded context владеет своими портами; adapters реализуют их.
- Зависимости направлены внутрь. Domain/application code не зависит от драйверов и конкретных adapters.
- Description operations выполняются в границе Description aggregate; Execution operations — в границе Execution aggregate.
- Type и Term могут иметь раздельные use cases и capability packages, сохраняя общий Description consistency boundary.
- SDK и публичные wire contracts не являются ограничением для целевой внутренней модели.
- Persistence schema и migration strategy проектируются отдельно и должны обеспечивать описанные identity, uniqueness, atomicity и referential-integrity guarantees.

## 7. Description и Execution как aggregate roots

Оба корня используют одинаковый принцип identity + revision и optimistic concurrency boundary, но не обязаны иметь одинаковый persisted root record.

| Аспект | Description | Execution |
|---|---|---|
| Identity / revision | `DescID` / `DescRN` | `ExecID` / `ExecRN` |
| OCC | Мутации Type/Term и namespace проверяют ожидаемый `DescRN`; root revision увеличивается один раз на команду | Мутации Execution проверяют ожидаемый `ExecRN`; root revision увеличивается при изменении принадлежащего Execution состояния |
| Root reference | `RootRef` содержит namespace (`DescNS`) и ожидаемую revision (`DescRN`); `RootPtr` содержит внутренний ID (`DescID`) и текущую revision (`DescRN`) | `RootRef` содержит qualified name (`ExecQN`) и ожидаемую revision (`ExecRN`); `RootPtr` содержит внутренний ID (`ExecID`) и текущую revision (`ExecRN`) |
| Persisted root record | Отдельная запись с ID, RN и namespace; namespace нужен для QN принадлежащих Type/Term | Отдельного root record с дополнительными root-owned атрибутами нет: ID/RN хранятся вместе с Evaluation в записи ExecEval |
| Repository port | `AddRec`, `GetRecByID`, `GetRecByNS`, `TouchRec`, `UpdateNS` | `TouchRef`; создание root происходит при создании EvalRec |
| Ownership | Один Type и принадлежащие ему Terms; Type/Term имеют собственные identity | Одна Evaluation и принадлежащие ей Variables/Connections |
| Bounded contexts | Отдельные реализации в `proc` и `pool` | Общий ADT/port, persistence adapters в `proc` и `pool` |
| Lifecycle | Создание, чтение root record, изменение и Retire Description | Создание вместе с Evaluation, чтение/изменение Evaluation и lifecycle Execution |

Различие `RootRec` / `AddRec` / `GetRec` у Description и отсутствие аналогичных операций у Execution является намеренным на основании текущего владения: Description хранит namespace, необходимый для разрешения QN принадлежащих Type/Term; у Execution нет дополнительного root-owned атрибута, который требовал бы отдельной записи. Его persisted identity/revision уже находится в записи Evaluation. Искусственно вводить пустой `ExecRootRec` или отдельную таблицу Execution root не требуется.

В обоих bounded contexts Description использует один и тот же ADT и repository contract. Внутренние операции адресуют агрегат через `RootPtr`; входящие команды разрешают внешний `RootRef` по namespace и проверяют ожидаемую revision. Persisted `RootRec` связывает внутренний `RootPtr` с namespace. Контексты используют отдельные Ent adapters и таблицы (`proc_desc_roots`, `pool_desc_roots`). Execution использует общий `execroot` ADT/port и контекстные adapters, обновляющие соответствующие записи `ExecEval`. Это согласованная симметрия на уровне границ контекстов, а не требование совпадения физической схемы.

Revision корня — OCC boundary агрегата, а не версия каждого дочернего объекта. Отдельные revisions Type/Term или Evaluation не добавляются этим переименованием. Текущие реализации и persistence adapters должны сохранять описанные выше границы; изменение их lifecycle выходит за scope переименования.

## 8. Отложенные вопросы

Этот ADR намеренно не определяет:

- конкретную физическую схему хранения Description, Type, Term, QN registry и Execution;
- миграцию существующих descriptor bindings к QN → TypeID/TermID;
- механизм обеспечения общей QN uniqueness constraint;
- точный идентификатор и retention policy pinned Type states для Client references;
- правила чтения retired Description, возможного восстановления и физического удаления;
- транзакционную реализацию операций, изменяющих несколько Execution aggregates.

Эти вопросы не меняют зафиксированные выше доменные границы и инварианты.
