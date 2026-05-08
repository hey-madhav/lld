package main

import "sync"

type Node struct {
	key   string
	value interface{}
	prev  *Node
	next  *Node
}

type LRUCache struct {
	capacity int
	cache    map[string]*Node
	head     *Node
	tail     *Node
	mu       sync.RWMutex
}

func (c *LRUCache) addNode(node *Node) {
	node.prev = c.head
	node.next = c.head.next

	c.head.next.prev = node
	c.head.next = node
}

func (c *LRUCache) removeNode(node *Node) {
	prev := node.prev
	next := node.next

	prev.next = next
	next.prev = prev
}

func (c *LRUCache) moveToFront(node *Node) {
	c.removeNode(node)
	c.addNode(node)
}

func (c *LRUCache) evictLRU() {
	lru := c.tail.prev
	c.removeNode(lru)
	delete(c.cache, lru.key)
}

func NewLRUCache(capacity int) *LRUCache {
	head := &Node{}
	tail := &Node{}

	head.next = tail
	tail.prev = head

	return &LRUCache{
		capacity: capacity,
		cache:    make(map[string]*Node),
		head:     head,
		tail:     tail,
	}
}

func (c *LRUCache) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	node, exists := c.cache[key]
	c.mu.RUnlock()

	if !exists {
		return nil, false
	}

	c.mu.Lock()
	c.moveToFront(node)
	c.mu.Unlock()

	return node.value, true
}

func (c *LRUCache) Put(key string, value interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if node, exists := c.cache[key]; exists {
		node.value = value
		c.moveToFront(node)
		return
	}

	newNode := &Node{
		key:   key,
		value: value,
	}
	c.cache[key] = newNode
	c.addNode(newNode)

	if len(c.cache) > c.capacity {
		c.evictLRU()
	}
}
