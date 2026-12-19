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

Execution is a separate aggregate root in each bounded context. It does not belong to Description.

### Identity and ownership

- `ExecID` is the stable identity of the Execution aggregate; `ExecRN` is its aggregate-level optimistic-concurrency revision.
- Execution has an explicit persisted root record. Evaluation records do not stand in for the Execution root and do not own its identity or revision.
- An Execution may own multiple independently identifiable Evaluations. Each Evaluation has a globally unique `EvalID`; its pointer combines that identity with the owning Execution's `RootPtr`.
- Evaluation state and Variables belong to the Evaluation. Their mutations are guarded by the owning Execution's `ExecRN`; no independent Evaluation revision is introduced.
- Execution declaration/imports and Exchange declarations are owned by the Execution aggregate.
- Communication is the domain concept represented by `execcomm` / `CommRec` / `CommMod`. Do not introduce a separate Connection concept.

### DriveExec command boundary

`DriveExec(context.Context, RootPtr, ExecSpec) (RootPtr, []identity.ADT, error)` is the create-or-mutate command for the Execution aggregate.

- A zero-valued input `RootPtr` creates a new Execution; the server allocates `ExecID` and the initial non-zero `ExecRN`.
- A non-zero input pointer addresses an existing Execution by `ExecID`; its `ExecRN` is the expected OCC revision.
- The command applies declaration/import changes, Evaluation initialization/steps, Exchange declarations, and Communication association atomically. A failure rolls back the complete command.
- A state-changing command advances the addressed root revision exactly once. A no-op preserves the revision.
- The response returns the current `RootPtr` and Evaluation IDs in the order of `ExecSpec.Evals`.
- `ExecSpec` is a partial-update command. Omitted declaration facets and omitted Evaluations/Exchanges are preserved; Evaluation and Exchange collections are not replacement snapshots.
- Imports target an existing Execution by stable `ExecID` and local alias. They are direct, one-way capabilities; self-import and transitive imports are rejected.
- Evaluation identity is global. `EvalID == 0` requests allocation; a non-zero ID must belong to the addressed Execution. An Evaluation is initialized once and its initialization is immutable.
- Evaluation initialization resolves `TermQN` to a logical `TermPtr`. Its liability and asset variables are persisted with the Evaluation; asset variables correspond positionally to the requested asset names.
- A Step appends one resolved expression to an Evaluation. At most one Step per Evaluation is accepted in a command, and a new Step is accepted only after the prior Step has completed.
- Exchange identity is `(ExecID, ExchName)`; its Type is resolved to a logical `TypePtr` and is immutable after declaration.

### Communication association

A Communication is one record connecting a Provider Evaluation's declared Exchange to a Client Evaluation. Its identity remains `CommID`; the Provider slot is unique by `(ProviderEvalID, ExchName)`. `ClientEvalID` is not globally unique because one Client Evaluation may associate with multiple Provider Communications.

The Communication record contains both endpoint root pointers and Evaluation IDs, the Exchange name, and the existing sequence/progress fields. Establishing an association updates the Communication and consumes its availability in the same transaction as the Client Execution command. It does not advance the Provider Execution revision. If concurrent clients race for one available Communication, the losing command aborts and retries outside the transaction with a fresh transaction and a new selection; no deterministic selection order is promised.

### Root references and persistence

- `RootPtr` contains `ExecID` and the current `ExecRN`; it is used to address an Execution internally and carries the expected revision for OCC.
- A zero-valued `RootPtr` requests creation; the server allocates the identity and initial revision. A non-zero pointer addresses an existing Execution by `ExecID`.
- `RootRec` persists the stable root identity and current revision. It has no qualified-name or namespace association.
- The shared `execroot.Repo` supports root creation, retrieval by `ExecID`, and OCC revision touch/update. The `proc` and `pool` bounded contexts provide separate persistence adapters.
- An Execution mutation advances its root revision once per successful state-changing command. A no-op does not advance it. Changes to Evaluation-owned state do not create an independent Evaluation revision.

### Communication

Communication links a Provider Evaluation and a Client Evaluation through a Provider-declared Exchange. It is represented by a Communication record, not by an aggregate shared by both endpoint Executions. The Provider and Client endpoint identities are references; they do not imply shared ownership or automatic revision changes in both Executions. Communication availability and association are updated atomically with the Client Execution command that establishes the association.

## 6. Архитектурные границы

- Core каждого bounded context владеет своими портами; adapters реализуют их.
- Зависимости направлены внутрь. Domain/application code не зависит от драйверов и конкретных adapters.
- Description operations выполняются в границе Description aggregate; Execution operations — в границе Execution aggregate.
- Type и Term могут иметь раздельные use cases и capability packages, сохраняя общий Description consistency boundary.
- SDK и публичные wire contracts не являются ограничением для целевой внутренней модели.
- Persistence schema и migration strategy проектируются отдельно и должны обеспечивать описанные identity, uniqueness, atomicity и referential-integrity guarantees.

## 7. Description and Execution as aggregate roots

Both aggregate roots use stable identity, a persisted root record, and one aggregate-level optimistic-concurrency revision. Their root records differ only in root-owned attributes and the corresponding lookup operations.

| Aspect | Description | Execution |
|---|---|---|
| Identity / revision | `DescID` / `DescRN` | `ExecID` / `ExecRN` |
| OCC | Mutations of Type/Term and namespace check expected `DescRN`; root revision advances once per command | Mutations of declaration, Evaluations, Exchanges, and owned state check expected `ExecRN`; root revision advances once per command |
| Root reference | `RootRef` contains namespace (`DescNS`) and expected revision (`DescRN`); `RootPtr` contains internal ID (`DescID`) and current revision (`DescRN`) | `RootPtr` contains internal ID (`ExecID`) and current revision (`ExecRN`); Execution addressing does not use a qualified name |
| Persisted root record | Separate record with ID, revision, and namespace association | Separate record with stable ID and revision; no namespace association |
| Repository port | `AddRec`, `GetRecByID`, `GetRecByNS`, `TouchRec`, `UpdateNS` | `AddRec`, `GetRecByID`, `TouchRec` |
| Ownership | Type and its Terms; Type/Term retain their own identities | Declaration/imports, zero or more Evaluations, and Exchange declarations; each Evaluation has its own `EvalID` |
| Bounded contexts | Separate implementations in `proc` and `pool` | Shared ADT/port, separate persistence adapters in `proc` and `pool` |

Execution root identity/revision must not be stored only in an Evaluation row: an Execution exists independently of the number of Evaluations it owns, including before any Evaluation is created. Multiple Evaluations may therefore reference one persisted Execution root without duplicating or independently advancing its revision.

Both bounded contexts use the shared `execroot` ADT and repository contract. Internal operations address the aggregate through `RootPtr`; root creation, retrieval, and OCC revision updates are implemented by context-specific adapters and tables. Execution has no QN or namespace binding: its stable `ExecID` is its identity.

A root revision is the OCC boundary of the aggregate, not a version of each child object. Separate Evaluation revisions are not introduced. Persistence adapters must preserve the same aggregate boundary even where `proc` and `pool` have different Evaluation and Variable persistence models.

## 8. Отложенные вопросы

Этот ADR намеренно не определяет:

- конкретную физическую схему хранения Description, Type, Term, QN registry и Execution;
- миграцию существующих descriptor bindings к QN → TypeID/TermID;
- механизм обеспечения общей QN uniqueness constraint;
- точный идентификатор и retention policy pinned Type states для Client references;
- правила чтения retired Description, возможного восстановления и физического удаления;
- транзакционную реализацию операций, изменяющих несколько Execution aggregates.

Эти вопросы не меняют зафиксированные выше доменные границы и инварианты.
