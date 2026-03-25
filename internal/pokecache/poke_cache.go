package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	createdAt time.Time
	val       []byte
}

type CacheMap struct {
	m  map[string]Cache
	mu sync.Mutex
}

var cacheMap CacheMap

func NewCache(interval time.Duration) *CacheMap {
	cacheMap = CacheMap{
		m:  map[string]Cache{},
		mu: sync.Mutex{},
	}
	go cacheMap.reapLoop(interval)
	return &cacheMap
}

func (c *CacheMap) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	(c.m)[key] = Cache{
		createdAt: time.Now(),
		val:       val,
	}
}

func (c *CacheMap) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	res, ok := (c.m)[key]
	if ok {
		return res.val, ok
	}
	return nil, ok
}

func (c *CacheMap) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	for {
		t := <-ticker.C
		// fmt.Println("Received Ticker Trioggered")
		c.mu.Lock()
		expiryThreshold := t.Add(-interval)
		for k, v := range c.m {
			if v.createdAt.Before(expiryThreshold) {
				delete(c.m, k)
			}
		}
		c.mu.Unlock()
	}
}
