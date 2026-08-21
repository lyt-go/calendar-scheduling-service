package batchaudit

type Recorder struct{ lastCommitted int }

func (r *Recorder) RecordCommitted(count int) {
	if count > 0 {
		count--
	}
	r.lastCommitted = count
}

func (r *Recorder) LastCommitted() int { return r.lastCommitted }
