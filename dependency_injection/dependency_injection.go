package dependencyinjection

type Notifier interface{ Send(message string) error }

type Service struct{ notifier Notifier }

func NewService(n Notifier) *Service { return &Service{notifier: n} }

func (s *Service) Confirm(orderID string) error {
	return s.notifier.Send("confirmed: " + orderID)
}
