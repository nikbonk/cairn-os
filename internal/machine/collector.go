package machine

type Collector interface {
	CollectResources(diskPath string) (Resources, error)
	// more methods in the future eg.
	// CollectServices(state string) (Services, error)
}

type HostCollector struct{}
