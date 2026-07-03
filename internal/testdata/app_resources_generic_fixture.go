package testdata

// AppResourcesGenericFixture exercises BuildConfig on a generic catalog slot (Server[T] pattern).
type AppResourcesGenericFixture struct {
	ServerHTTP WireGenericServer[string] `ecfg:"SERVER_HTTP_ITEM"`
}

type WireGenericServer[T any] struct{}

func (WireGenericServer[T]) BuildConfig() (configBuilder, error) {
	return genericServerSpec[T]{}, nil
}

type genericServerSpec[T any] struct {
	Label Label
	Host  hostLeaf
	Port  Port
}

func (genericServerSpec[T]) Build() (any, error) { return &WireGenericServer[T]{}, nil }
