import "../../any/exec/root.tsp";
import "../../any/identifiers.tsp";

namespace OrgLang.Agcy.Exec;

/** Specification for creating or editing an AgcyRoot and its credentials. */
model AgcySpec {
  /** Globally unique symbolic name of the human identity. */
  agcy_sn: Any.Symbol;
  /** Credentials to add or update, keyed by their symbolic names. */
  creds: CredSpec[];
}

/** Credential upsert specification. */
model CredSpec {
  cred_sn: Any.Symbol;
  /** Password credential data. Omit when no password update is requested. */
  password?: PasswordSpec;
}

/** Password supplied over HTTPS; the server hashes it with Argon2id. */
model PasswordSpec {
  @minLength(1) password: string;
}

/** Public AgcyRoot record; credential secrets and hashes are excluded. */
model AgcyRec {
  agcy_ptr: Any.Exec.RootPtr;
  agcy_sn: Any.Symbol;
  creds: CredRec[];
}

/** Public credential metadata. */
model CredRec {
  cred_sn: Any.Symbol;
  cred_type: CredType;
}

/** Authentication method kinds supported by the domain. */
enum CredType {
  Password: "password",
}

/** Data required to authenticate and create a Session. */
model SessSpec {
  cred_sn: Any.Symbol;
  @minLength(1) password: string;
}
