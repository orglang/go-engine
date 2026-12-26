import "../../any/exec/root.tsp";
import "../../any/identifiers.tsp";

namespace OrgLang.Agcy.Exec;

/** Public identity snapshot. Secret material is never included. */
model AgcySnap {
  agcy_ptr: Any.Exec.RootPtr;
  creds: CredSnap[];
  sessions: SessionSnap[];
}

/** Public metadata for an authentication method; password hashes are private. */
model CredSnap {
  cred_id: Any.Identity;
  cred_type: CredType;
  created_at: utcDateTime;
}

/** Authentication method kinds supported by the domain. */
enum CredType {
  Password: "password",
}

/** Public Session metadata; the bearer token is returned only at creation. */
model SessionSnap {
  session_id: Any.Identity;
  created_at: utcDateTime;
}
