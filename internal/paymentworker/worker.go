package paymentworker

type Update struct {
	Attempt int
	State   string
}

type Worker struct {
	Started chan<- struct{}
	Gate    <-chan struct{}
	Charges chan<- string
}

func (w *Worker) Start(bookingID string) <-chan Update {
	updates := make(chan Update, 2)
	w.Started <- struct{}{}
	w.Charges <- bookingID
	go func() {
		<-w.Gate
		updates <- Update{Attempt: 1, State: "failed"}
	}()
	w.Charges <- bookingID
	updates <- Update{Attempt: 2, State: "confirmed"}
	return updates
}
