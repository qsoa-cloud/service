package service

import (
	"errors"
	"net"
	"slices"
	"sync"
	"testing"

	"github.com/opentracing/opentracing-go"
)

type testCloser func() error

func (f testCloser) Close() error { return f() }

type shutdownService struct{ events *[]string }

func (shutdownService) GetName() string { return "shutdown" }

func (s shutdownService) Serve(_ net.Listener, wg *sync.WaitGroup) {
	*s.events = append(*s.events, "stopped")
	wg.Done()
}

func TestRunClosesResources(t *testing.T) {
	oldServices, oldAddrs := services, servicesAddr
	oldClosers := closers
	oldTracer := opentracing.GlobalTracer()
	t.Cleanup(func() {
		services, servicesAddr = oldServices, oldAddrs
		closers = oldClosers
		opentracing.SetGlobalTracer(oldTracer)
	})
	services = make(map[string]Service)
	servicesAddr = make(map[string]*string)
	closers = nil

	var events []string
	RegisterClientService(shutdownService{&events})
	RegisterCloser(nil)
	RegisterCloser(testCloser(func() error {
		events = append(events, "first")
		return nil
	}))
	RegisterCloser(testCloser(func() error {
		events = append(events, "second")
		return errors.New("close failed")
	}))

	Run()
	if want := []string{"stopped", "second", "first"}; !slices.Equal(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}

	// A later run must not close the same resources again.
	services = nil
	events = nil
	Run()
	if len(events) != 0 {
		t.Errorf("second run closed resources again: %v", events)
	}
}
