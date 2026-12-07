import "../../any/identifiers.tsp";
import "../../any/desc/root.tsp";

namespace OrgLang.Proc;

model DecSnap {
  term_id: Any.Identity;
  desc_ref: Any.Desc.RootRef;
  term_qn: Any.Uniqsym;
  sig_ck: Any.Contkey;
}
