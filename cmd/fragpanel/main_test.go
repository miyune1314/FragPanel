package main

import (
	"net"
	"strings"
	"testing"
)

func TestListenPanelOccupiedAddress(t *testing.T) {
	occupied, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("occupy ephemeral address: %v", err)
	}
	defer occupied.Close()

	addr := occupied.Addr().String()
	listener, err := listenPanel(addr)
	if listener != nil {
		listener.Close()
		t.Fatal("listenPanel returned a listener for an occupied address")
	}
	if err == nil {
		t.Fatal("listenPanel succeeded for an occupied address")
	}
	for _, want := range []string{addr, "already in use", "FRAGPANEL_ADDR"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not contain %q", err, want)
		}
	}
}

func TestListenPanelInvalidAddress(t *testing.T) {
	addr := "127.0.0.1:invalid"
	listener, err := listenPanel(addr)
	if listener != nil {
		listener.Close()
		t.Fatal("listenPanel returned a listener for an invalid address")
	}
	if err == nil {
		t.Fatal("listenPanel succeeded for an invalid address")
	}
	if !strings.Contains(err.Error(), addr) {
		t.Errorf("error %q does not contain address %q", err, addr)
	}
}
