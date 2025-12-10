package pokecache

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestAddGet(t *testing.T) {
	const interval = 5 * time.Second
	cases := []struct {
		key string
		val []byte
	}{
		{
			key: "https://example.com",
			val: []byte("testdata"),
		},
		{
			key: "https://example.com/path",
			val: []byte("moretestdata"),
		},
	}

	for i, c := range cases {
		t.Run(fmt.Sprintf("Test case %v", i), func(t *testing.T) {
			cache := NewCache(interval)
			cache.Add(c.key, c.val)
			val, ok := cache.Get(c.key)
			if !ok {
				t.Errorf("expected to find key")
				return
			}
			if string(val) != string(c.val) {
				t.Errorf("expected to find value")
				return
			}
		})
	}
}

func TestReapLoop(t *testing.T) {
	const baseTime = 5 * time.Millisecond
	const waitTime = baseTime + 5*time.Millisecond
	cache := NewCache(baseTime)
	cache.Add("https://example.com", []byte("testdata"))

	_, ok := cache.Get("https://example.com")
	if !ok {
		t.Errorf("expected to find key")
		return
	}

	time.Sleep(waitTime)

	_, ok = cache.Get("https://example.com")
	if ok {
		t.Errorf("expected to not find key")
		return
	}
}

func TestGetNonExistent(t *testing.T) {
	const interval = 5 * time.Second
	cache := NewCache(interval)

	_, ok := cache.Get("https://nonexistent.com")
	if ok {
		t.Errorf("expected to not find non-existent key")
		return
	}
}

func TestMultipleEntries(t *testing.T) {
	const interval = 5 * time.Second
	cache := NewCache(interval)

	// Add multiple entries
	entries := map[string][]byte{
		"key1": []byte("value1"),
		"key2": []byte("value2"),
		"key3": []byte("value3"),
	}

	for key, val := range entries {
		cache.Add(key, val)
	}

	// Verify all entries exist
	for key, expectedVal := range entries {
		val, ok := cache.Get(key)
		if !ok {
			t.Errorf("expected to find key %s", key)
			return
		}
		if string(val) != string(expectedVal) {
			t.Errorf("expected value %s for key %s, got %s", string(expectedVal), key, string(val))
			return
		}
	}
}

func TestReapLoopDoesNotRemoveBeforeInterval(t *testing.T) {
	const baseTime = 100 * time.Millisecond
	const waitTime = 50 * time.Millisecond // Wait less than the interval
	cache := NewCache(baseTime)
	cache.Add("https://example.com", []byte("testdata"))

	time.Sleep(waitTime)

	_, ok := cache.Get("https://example.com")
	if !ok {
		t.Errorf("expected to find key before interval expired")
		return
	}
}

func TestUpdateExistingKey(t *testing.T) {
	const interval = 5 * time.Second
	cache := NewCache(interval)

	// Add initial value
	cache.Add("https://example.com", []byte("initial"))

	val, ok := cache.Get("https://example.com")
	if !ok {
		t.Errorf("expected to find key")
		return
	}
	if string(val) != "initial" {
		t.Errorf("expected initial value, got %s", string(val))
		return
	}

	// Update the value
	cache.Add("https://example.com", []byte("updated"))

	val, ok = cache.Get("https://example.com")
	if !ok {
		t.Errorf("expected to find key after update")
		return
	}
	if string(val) != "updated" {
		t.Errorf("expected updated value, got %s", string(val))
		return
	}
}

func TestConcurrentAccess(t *testing.T) {
	const interval = 5 * time.Second
	cache := NewCache(interval)

	// Use a wait group to synchronize goroutines
	var wg sync.WaitGroup
	numGoroutines := 10

	// Concurrently add entries
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			key := fmt.Sprintf("key%d", index)
			val := []byte(fmt.Sprintf("value%d", index))
			cache.Add(key, val)
		}(i)
	}

	wg.Wait()

	// Verify all entries were added
	for i := 0; i < numGoroutines; i++ {
		key := fmt.Sprintf("key%d", i)
		expectedVal := fmt.Sprintf("value%d", i)
		val, ok := cache.Get(key)
		if !ok {
			t.Errorf("expected to find key %s", key)
			return
		}
		if string(val) != expectedVal {
			t.Errorf("expected value %s for key %s, got %s", expectedVal, key, string(val))
			return
		}
	}

	// Concurrently read entries
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			key := fmt.Sprintf("key%d", index)
			expectedVal := fmt.Sprintf("value%d", index)
			val, ok := cache.Get(key)
			if !ok {
				t.Errorf("expected to find key %s", key)
				return
			}
			if string(val) != expectedVal {
				t.Errorf("expected value %s for key %s, got %s", expectedVal, key, string(val))
				return
			}
		}(i)
	}

	wg.Wait()
}

func TestReapLoopMultipleEntries(t *testing.T) {
	const baseTime = 50 * time.Millisecond
	cache := NewCache(baseTime)

	// Add first entry
	cache.Add("key1", []byte("value1"))

	// Wait a bit, then add second entry
	time.Sleep(30 * time.Millisecond)
	cache.Add("key2", []byte("value2"))

	// Wait for first entry to expire but not the second
	time.Sleep(30 * time.Millisecond)

	// First entry should be gone
	_, ok := cache.Get("key1")
	if ok {
		t.Errorf("expected key1 to be expired")
		return
	}

	// Second entry should still exist
	_, ok = cache.Get("key2")
	if !ok {
		t.Errorf("expected key2 to still exist")
		return
	}
}
