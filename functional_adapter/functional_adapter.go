package functionaladapter

type Handler interface{ Handle(string) error }

type HandlerFunc func(string) error

func (f HandlerFunc) Handle(event string) error { return f(event) }

func Dispatch(handler Handler, events ...string) error {
	for _, event := range events {
		if err := handler.Handle(event); err != nil {
			return err
		}
	}
	return nil
}
