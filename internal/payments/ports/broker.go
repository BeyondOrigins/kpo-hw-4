package ports

type Broker interface {
	MessageConsumer
	MessagePublisher
}
