package pokecache

import (
	"reflect"
	"sync"
	"testing"
	"time"
)

func TestNewCache(t *testing.T) {
	interval := 500 * time.Millisecond
	got := NewCache(interval)
	expected := CacheMap{
		m:  map[string]Cache{},
		mu: sync.Mutex{},
	}
	if !reflect.DeepEqual(*got, expected) {
		t.Errorf("New cahce test failed")
	}
}

func TestCacheAddGet(t *testing.T) {
	interval := 500 * time.Millisecond
	cache := NewCache(interval)
	s := "Abhinav Kumar"
	byte := []byte(s)
	(*cache).Add("Key", byte)
	got, ok := (*cache).Get("Key")
	if !ok {
		t.Errorf("TestCacheAddGet - Retrieval failed")
	}
	if string(got) != s {
		t.Errorf("TestCacheAddGet - Strings are not equal. Expected : %s ; Got: %s", s, got)
	}
}
