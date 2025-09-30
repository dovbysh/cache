package cache

import (
	"sync"
	"testing"
	"time"
)

func TestCache_Set(t *testing.T) {
	t.Run("basic set without TTL", func(t *testing.T) {
		c := New[string, int]()
		c.Set("key", 123, 0)

		if c.Len() != 1 {
			t.Errorf("expected 1 item, got %d", c.Len())
		}
		val, exists := c.Get("key")
		if !exists {
			t.Error("key not found in cache")
		}
		if val != 123 {
			t.Errorf("expected value 123, got %d", val)
		}
	})

	t.Run("set with TTL", func(t *testing.T) {
		c := New[string, int]()
		c.Set("key", 123, time.Minute)

		val, exists := c.Get("key")
		if !exists {
			t.Fatal("key not found in cache")
		}
		if val != 123 {
			t.Errorf("expected value 123, got %d", val)
		}
	})

	t.Run("overwrite existing value", func(t *testing.T) {
		c := New[string, int]()
		c.Set("key", 123, 0)
		c.Set("key", 456, 0)

		if c.Len() != 1 {
			t.Errorf("expected 1 item, got %d", c.Len())
		}
		val, exists := c.Get("key")
		if !exists {
			t.Error("key not found in cache")
		}
		if val != 456 {
			t.Errorf("expected value 456, got %d", val)
		}
	})

	t.Run("concurrent access", func(t *testing.T) {
		c := New[int, int]()
		var wg sync.WaitGroup
		numGoroutines := 100

		wg.Add(numGoroutines)
		for i := 0; i < numGoroutines; i++ {
			go func(val int) {
				defer wg.Done()
				c.Set(val, val, 0)
			}(i)
		}
		wg.Wait()

		if c.Len() != numGoroutines {
			t.Errorf("expected %d items, got %d", numGoroutines, c.Len())
		}
		for i := 0; i < numGoroutines; i++ {
			val, exists := c.Get(i)
			if !exists {
				t.Errorf("key %d not found in cache", i)
			}
			if val != i {
				t.Errorf("expected value %d, got %d", i, val)
			}
		}
	})
}
func TestCache_Get(t *testing.T) {
	t.Run("get existing item", func(t *testing.T) {
		c := New[string, int]()
		c.Set("key", 123, 0)

		val, exists := c.Get("key")
		if !exists {
			t.Error("expected item to exist")
		}
		if val != 123 {
			t.Errorf("expected value 123, got %d", val)
		}
	})

	t.Run("get non-existing item", func(t *testing.T) {
		c := New[string, int]()
		_, exists := c.Get("key")
		if exists {
			t.Error("expected item to not exist")
		}
	})

	t.Run("get expired item", func(t *testing.T) {
		c := New[string, int]()
		c.Set("key", 123, time.Millisecond)
		time.Sleep(2 * time.Millisecond)

		_, exists := c.Get("key")
		if exists {
			t.Error("expected expired item to not exist")
		}
	})

	t.Run("concurrent access", func(t *testing.T) {
		c := New[int, int]()
		numGoroutines := 100

		for i := 0; i < numGoroutines; i++ {
			c.Set(i, i, 0)
		}

		var wg sync.WaitGroup
		wg.Add(numGoroutines)
		for i := 0; i < numGoroutines; i++ {
			go func(val int) {
				defer wg.Done()
				got, exists := c.Get(val)
				if !exists {
					t.Errorf("key %d should exist", val)
				}
				if got != val {
					t.Errorf("expected %d, got %d", val, got)
				}
			}(i)
		}
		wg.Wait()
	})
}

func TestCache_Delete(t *testing.T) {
	t.Run("delete existing item", func(t *testing.T) {
		c := New[string, int]()
		c.Set("key", 123, 0)

		c.Delete("key")

		_, exists := c.Get("key")
		if exists {
			t.Error("expected item to not exist after delete")
		}
	})

	t.Run("delete non-existing item", func(t *testing.T) {
		c := New[string, int]()
		c.Delete("key") // should not panic
	})

	t.Run("concurrent deletes", func(t *testing.T) {
		c := New[int, int]()
		numGoroutines := 100

		for i := 0; i < numGoroutines; i++ {
			c.Set(i, i, 0)
		}

		var wg sync.WaitGroup
		wg.Add(numGoroutines)
		for i := 0; i < numGoroutines; i++ {
			go func(val int) {
				defer wg.Done()
				c.Delete(val)
			}(i)
		}
		wg.Wait()

		if c.Len() != 0 {
			t.Errorf("expected 0 items after all deletes, got %d", c.Len())
		}
	})
}

func TestCache_Keys(t *testing.T) {
	t.Run("keys from empty cache", func(t *testing.T) {
		c := New[string, int]()
		keys := c.Keys()
		if len(keys) != 0 {
			t.Errorf("expected 0 keys, got %d", len(keys))
		}
	})

	t.Run("keys from cache with items", func(t *testing.T) {
		c := New[string, int]()
		c.Set("key1", 1, 0)
		c.Set("key2", 2, 0)
		c.Set("key3", 3, 0)

		keys := c.Keys()
		if len(keys) != 3 {
			t.Errorf("expected 3 keys, got %d", len(keys))
		}

		keyMap := make(map[string]bool)
		for _, k := range keys {
			keyMap[k] = true
		}
		if !keyMap["key1"] || !keyMap["key2"] || !keyMap["key3"] {
			t.Error("expected all keys to be present")
		}
	})

	t.Run("keys excludes expired items", func(t *testing.T) {
		c := New[string, int]()
		c.Set("active", 1, 0)
		c.Set("expired", 2, time.Millisecond)
		time.Sleep(2 * time.Millisecond)

		keys := c.Keys()
		if len(keys) != 1 {
			t.Errorf("expected 1 key, got %d", len(keys))
		}
		if len(keys) > 0 && keys[0] != "active" {
			t.Errorf("expected key 'active', got '%s'", keys[0])
		}
	})
}

func TestCache_Len(t *testing.T) {
	t.Run("length of empty cache", func(t *testing.T) {
		c := New[string, int]()
		if c.Len() != 0 {
			t.Errorf("expected length 0, got %d", c.Len())
		}
	})

	t.Run("length with items", func(t *testing.T) {
		c := New[string, int]()
		c.Set("key1", 1, 0)
		c.Set("key2", 2, 0)
		c.Set("key3", 3, 0)

		if c.Len() != 3 {
			t.Errorf("expected length 3, got %d", c.Len())
		}
	})

	t.Run("length excludes expired items", func(t *testing.T) {
		c := New[string, int]()
		c.Set("active", 1, 0)
		c.Set("expired", 2, time.Millisecond)
		time.Sleep(2 * time.Millisecond)

		if c.Len() != 1 {
			t.Errorf("expected length 1, got %d", c.Len())
		}
	})

	t.Run("length after delete", func(t *testing.T) {
		c := New[string, int]()
		c.Set("key1", 1, 0)
		c.Set("key2", 2, 0)

		c.Delete("key1")

		if c.Len() != 1 {
			t.Errorf("expected length 1 after delete, got %d", c.Len())
		}
	})
}
