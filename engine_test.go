package main

import (
	"testing"
	"time"
)

func TestEngine_SetGetKeyValue(t *testing.T) {
	e := NewEngine()
	e.Set("foo", "bar")

	value, err := e.Get("foo")

	if err != nil {
		t.Error("value should be bar")
	}

	if value != "bar" {
		t.Error("value should be bar")
	}

	_, err = e.Get("notfound")

	if err == nil {
		t.Error("should return error")
	}
}

func TestEngine_Compact(t *testing.T) {
	clearStorage()

	v1 := "latestvalue1"
	v2 := "latestvalue2"

	e := NewEngine()
	e.Set("Key1", "value1")

	e.Set("Key2", "value2")

	e.Set("Key1", v1)

	e.Set("Key2", v2)

	e.Set("Key3", "Value3")

	go e.Compact()

	time.Sleep((SleepingTime + 3) * time.Second)

	content, _ := e.loadContentFromFile()
	if (len(content)) != 3 {
		t.Errorf("Should be %d, found %d", 3, len(content))
	}
}

func TestEngine_Restore(t *testing.T) {

	clearStorage()

	e := NewEngine()

	e.Set("Key1_Restore", "value1")

	e.Set("Key2_restore", "value2")

	e.Set("Key3", "Value3")

	e.Close()

	e = NewEngine()

	e.Restore()

	v, _ := e.Get("Key1_Restore")

	if v != "value1" {
		t.Errorf("expected %s, got %s", "value1", v)
	}
}

func TestEngine_DeleteKeyFromFile(t *testing.T) {
	clearStorage()
	e := NewEngine()

	e.Set("Key1_delete", "value1")

	e.Set("Key2_delete", "value2")

	e.Set("Key3_delete", "Value3")

	e.Delete("Key1_delete")
	e.Delete("Key2_delete")

	go e.Compact()

	time.Sleep((SleepingTime + 3) * time.Second)

	content, _ := e.loadContentFromFile()

	print(content)

	if (len(content)) != 1 {
		t.Errorf("Should be %d, found %d", 3, len(content))
	}
}
