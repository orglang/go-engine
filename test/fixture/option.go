package fixture

// Option configures a test fixture value.
type Option[T any] func(*T)
