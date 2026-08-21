package invitecollector

import "calendar/internal/inviteconsumer"

func Collect(receipts <-chan inviteconsumer.Receipt, scheduled <-chan struct{}) []inviteconsumer.Receipt {
	var result []inviteconsumer.Receipt
	for {
		select {
		case <-scheduled:
			return result
		case receipt, ok := <-receipts:
			if !ok {
				return result
			}
			result = append(result, receipt)
		}
	}
}
