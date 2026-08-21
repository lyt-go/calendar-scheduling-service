package inviteproducer

type Job struct{ Email string }

type Batch struct {
	Jobs      []Job
	Scheduled chan struct{}
	Done      chan struct{}
}

func New(emails []string) *Batch {
	jobs := make([]Job, 0, len(emails))
	for _, email := range emails {
		jobs = append(jobs, Job{Email: email})
	}
	return &Batch{Jobs: jobs, Scheduled: make(chan struct{}), Done: make(chan struct{})}
}

func (b *Batch) AbortSignal() <-chan struct{} { return b.Scheduled }
