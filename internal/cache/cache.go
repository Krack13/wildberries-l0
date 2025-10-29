package cache

import (
	"sync"

	"wb-l0/internal/models"
)

type Cache struct {
	mu     sync.RWMutex
	orders map[string]*models.Order
}

func New() *Cache {
	return &Cache{
		orders: make(map[string]*models.Order),
	}
}

func (c *Cache) Set(orderUID string, order *models.Order) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.orders[orderUID] = order
}

func (c *Cache) Get(orderUID string) (*models.Order, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	order, exists := c.orders[orderUID]
	return order, exists
}

func (c *Cache) GetAll() map[string]*models.Order {
	c.mu.RLock()
	defer c.mu.RUnlock()

	result := make(map[string]*models.Order, len(c.orders))
	for k, v := range c.orders {
		result[k] = v
	}

	return result
}

func (c *Cache) Delete(orderUID string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.orders, orderUID)
}

func (c *Cache) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return len(c.orders)
}

func (c *Cache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.orders = make(map[string]*models.Order)
}

func (c *Cache) Restore(orders []*models.Order) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.orders = make(map[string]*models.Order, len(orders))
	for _, order := range orders {
		c.orders[order.OrderUID] = order
	}
}
