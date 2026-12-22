package main

import (
	"testing"

	"github.com/web-casa/divemakeup/internal/domain"
	"github.com/web-casa/divemakeup/internal/ipc"
)

func TestMatchUniqueUIElementAndStatePredicate(t *testing.T) {
	elems := []ipc.ObservedUIElement{
		{ID: "1", Role: "AXButton", Name: "Search", Bounds: domain.Rect{X: 100, Y: 50, Width: 80, Height: 30}, Enabled: true},
		{ID: "2", Role: "AXCheckBox", Name: "Auto Save", Bounds: domain.Rect{X: 10, Y: 20, Width: 40, Height: 20}, Checked: true},
		{ID: "3", Role: "AXButton", Name: "Save", Bounds: domain.Rect{X: 200, Y: 50, Width: 60, Height: 30}},
		{ID: "4", Role: "AXButton", Name: "Save", Bounds: domain.Rect{X: 300, Y: 50, Width: 60, Height: 30}},
	}

	el, err := matchUniqueUIElement(elems, "search", "")
	if err != nil || el.ID != "1" {
		t.Fatalf("expected unique case-insensitive match for search, got %+v err=%v", el, err)
	}
	if _, err := matchUniqueUIElement(elems, "Auto Save", "checked"); err != nil {
		t.Fatalf("expected checked predicate to pass, got %v", err)
	}
	if _, err := matchUniqueUIElement(elems, "Auto Save", "unchecked"); err == nil {
		t.Fatal("expected unchecked predicate to fail closed")
	}
	if _, err := matchUniqueUIElement(elems, "Save", ""); err == nil {
		t.Fatal("expected ambiguous control (>1 match) to fail closed")
	}
	if _, err := matchUniqueUIElement(elems, "Missing", ""); err == nil {
		t.Fatal("expected missing control (0 matches) to fail closed")
	}
}
