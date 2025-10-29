package cache

import (
	"sync"
	"testing"

	// "time"

	"wb-l0/internal/models"
)

func TestCache_SetAndGet(t *testing.T) {
	c := New()

	order := &models.Order{
		OrderUID:    "test-123",
		TrackNumber: "TRACK123",
		CustomerID:  "customer-1",
	}

	c.Set(order.OrderUID, order)

	retrieved, exists := c.Get(order.OrderUID)
	if !exists {
		t.Fatal("Order should exist in cache")
	}

	if retrieved.OrderUID != order.OrderUID {
		t.Errorf("Expected order_uid %s, got %s", order.OrderUID, retrieved.OrderUID)
	}
}

func TestCache_GetNonExistent(t *testing.T) {
	c := New()

	_, exists := c.Get("non-existent")
	if exists {
		t.Fatal("Non-existent order should not exist")
	}
}

func TestCache_Delete(t *testing.T) {
	c := New()

	order := &models.Order{OrderUID: "test-delete"}
	c.Set(order.OrderUID, order)

	if _, exists := c.Get(order.OrderUID); !exists {
		t.Fatal("Order should exist before deletion")
	}

	c.Delete(order.OrderUID)

	if _, exists := c.Get(order.OrderUID); exists {
		t.Fatal("Order should not exist after deletion")
	}
}

func TestCache_Size(t *testing.T) {
	c := New()

	if c.Size() != 0 {
		t.Errorf("Expected size 0, got %d", c.Size())
	}

	for i := 0; i < 5; i++ {
		order := &models.Order{OrderUID: string(rune(i))}
		c.Set(order.OrderUID, order)
	}

	if c.Size() != 5 {
		t.Errorf("Expected size 5, got %d", c.Size())
	}
}

func TestCache_Clear(t *testing.T) {
	c := New()

	for i := 0; i < 5; i++ {
		order := &models.Order{OrderUID: string(rune(i))}
		c.Set(order.OrderUID, order)
	}

	c.Clear()

	if c.Size() != 0 {
		t.Errorf("Expected size 0 after clear, got %d", c.Size())
	}
}

func TestCache_Restore(t *testing.T) {
	c := New()

	orders := []*models.Order{
		{OrderUID: "order-1"},
		{OrderUID: "order-2"},
		{OrderUID: "order-3"},
	}

	c.Restore(orders)

	if c.Size() != 3 {
		t.Errorf("Expected size 3, got %d", c.Size())
	}

	for _, order := range orders {
		if _, exists := c.Get(order.OrderUID); !exists {
			t.Errorf("Order %s should exist after restore", order.OrderUID)
		}
	}
}

func TestCache_ConcurrentAccess(t *testing.T) {
	c := New()

	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			order := &models.Order{OrderUID: string(rune(id))}
			c.Set(order.OrderUID, order)
		}(i)
	}

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			c.Get(string(rune(id)))
		}(i)
	}

	wg.Wait()

}

func BenchmarkCache_Set(b *testing.B) {
	c := New()
	order := &models.Order{OrderUID: "bench-order"}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.Set(order.OrderUID, order)
	}
}

func BenchmarkCache_Get(b *testing.B) {
	c := New()
	order := &models.Order{OrderUID: "bench-order"}
	c.Set(order.OrderUID, order)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.Get(order.OrderUID)
	}
}

func BenchmarkCache_ConcurrentReads(b *testing.B) {
	c := New()

	for i := 0; i < 1000; i++ {
		order := &models.Order{OrderUID: string(rune(i))}
		c.Set(order.OrderUID, order)
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			c.Get(string(rune(0)))
		}
	})
}
