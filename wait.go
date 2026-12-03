package noderings

import (
	"context"
	"fmt"
	"iter"
	"time"
)

// Collect reads an iterator, such as ListVirtualMachinesAll, into a slice.
// It stops at the first error and returns the items read so far with it.
func Collect[T any](seq iter.Seq2[T, error]) ([]T, error) {
	var out []T
	for v, err := range seq {
		if err != nil {
			return out, err
		}
		out = append(out, v)
	}
	return out, nil
}

// WaitOptions configure the Wait helpers.
type WaitOptions struct {
	// Interval between checks. Zero means 5 seconds.
	Interval time.Duration
	// Timeout for the whole wait. Zero means 15 minutes. The context's own
	// deadline also applies.
	Timeout time.Duration
	// MaxInterval caps the interval of helpers that back off between checks
	// (WaitForDomainOrder). Zero means 30 seconds.
	MaxInterval time.Duration
}

func (o *WaitOptions) defaults() (time.Duration, time.Duration) {
	interval, timeout := 5*time.Second, 15*time.Minute
	if o != nil {
		if o.Interval > 0 {
			interval = o.Interval
		}
		if o.Timeout > 0 {
			timeout = o.Timeout
		}
	}
	return interval, timeout
}

// WaitForVirtualMachine polls a virtual machine until done returns true and
// returns the last state read. A NotFound error is returned as is, so waiting
// for a deletion can check IsNotFound.
func (c *Client) WaitForVirtualMachine(ctx context.Context, id string, opts *WaitOptions, done func(*VirtualMachine) bool) (*VirtualMachine, error) {
	interval, timeout := opts.defaults()
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	t := time.NewTicker(interval)
	defer t.Stop()
	var last *VirtualMachine
	timedOut := func() (*VirtualMachine, error) {
		status := OperationStatusUnspecified
		if last != nil {
			status = last.OperationStatus
		}
		return last, fmt.Errorf("noderings: waiting for virtual machine %s: %w (last status %s)", id, ctx.Err(), status)
	}
	for {
		vm, err := c.VirtualMachine.GetVirtualMachine(ctx, id)
		if err != nil {
			if ctx.Err() != nil {
				return timedOut()
			}
			return nil, err
		}
		last = vm
		if done(vm) {
			return vm, nil
		}
		select {
		case <-ctx.Done():
			return timedOut()
		case <-t.C:
		}
	}
}

// WaitForVirtualMachineStatus waits until the virtual machine is in one of
// the given statuses, for example OperationStatusStarted.
func (c *Client) WaitForVirtualMachineStatus(ctx context.Context, id string, opts *WaitOptions, statuses ...OperationStatus) (*VirtualMachine, error) {
	return c.WaitForVirtualMachine(ctx, id, opts, func(vm *VirtualMachine) bool {
		for _, s := range statuses {
			if vm.OperationStatus == s {
				return true
			}
		}
		return false
	})
}

// WaitForVirtualMachineDeleted waits until the virtual machine is gone.
func (c *Client) WaitForVirtualMachineDeleted(ctx context.Context, id string, opts *WaitOptions) error {
	_, err := c.WaitForVirtualMachine(ctx, id, opts, func(vm *VirtualMachine) bool {
		return vm.OperationStatus == OperationStatusDeleted
	})
	if IsNotFound(err) {
		return nil
	}
	return err
}

// DomainOrderFinal reports whether a domain order state is final: completed,
// partially completed, failed, canceled or expired. An order in review or
// still processing is not final.
func DomainOrderFinal(state DomainOrderState) bool {
	switch state {
	case DomainOrderStateCompleted, DomainOrderStatePartiallyCompleted,
		DomainOrderStateFailed, DomainOrderStateCanceled, DomainOrderStateExpired:
		return true
	}
	return false
}

// WaitForDomainOrder polls a domain order (after CheckoutDomainOrder) until it
// is final (see DomainOrderFinal) and returns it. Check the order's State and
// each item's State: a partially completed order registered only some names,
// and only those are charged.
//
// The first check is immediate; the interval then grows by half after each
// check, from opts.Interval (default 2 seconds) up to opts.MaxInterval
// (default 30 seconds). On timeout or cancellation the last order read is
// returned with the error. Some registries take hours or days to confirm a
// registration; the order stays PROCESSING (items SUBMITTED) meanwhile, so a
// timeout does not mean the order failed.
func (c *Client) WaitForDomainOrder(ctx context.Context, id string, opts *WaitOptions) (*DomainOrder, error) {
	interval, timeout := 2*time.Second, 15*time.Minute
	maxInterval := 30 * time.Second
	if opts != nil {
		if opts.Interval > 0 {
			interval = opts.Interval
		}
		if opts.Timeout > 0 {
			timeout = opts.Timeout
		}
		if opts.MaxInterval > 0 {
			maxInterval = opts.MaxInterval
		}
	}
	maxInterval = max(maxInterval, interval)
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	var last *DomainOrder
	timedOut := func() (*DomainOrder, error) {
		state := DomainOrderStateUnspecified
		if last != nil {
			state = last.State
		}
		return last, fmt.Errorf("noderings: waiting for domain order %s: %w (last state %s)", id, ctx.Err(), state)
	}
	t := time.NewTimer(0)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return timedOut()
		case <-t.C:
		}
		order, err := c.DomainOrder.GetDomainOrder(ctx, id)
		if err != nil {
			if ctx.Err() != nil {
				return timedOut()
			}
			return last, err
		}
		last = order
		if DomainOrderFinal(order.State) {
			return order, nil
		}
		t.Reset(interval)
		interval = min(interval+interval/2, maxInterval)
	}
}
