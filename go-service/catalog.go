package main

import "sync"

// Course — курс в каталоге.
type Course struct {
	ID      int      `json:"id"`
	Title   string   `json:"title" binding:"required,min=2,max=100"`
	Teacher string   `json:"teacher" binding:"required,min=2,max=100"`
	Price   float64  `json:"price" binding:"required,gt=0"`
	Tags    []string `json:"tags" binding:"omitempty,dive,min=1,max=30"`
}

// courseCatalog хранит курсы в памяти в порядке добавления.
// Мьютекс нужен, потому что Gin обрабатывает запросы в разных горутинах.
type courseCatalog struct {
	mu      sync.Mutex
	courses []Course
}

func newCourseCatalog() *courseCatalog {
	return &courseCatalog{courses: make([]Course, 0, 16)}
}

func (cc *courseCatalog) add(c Course) Course {
	cc.mu.Lock()
	defer cc.mu.Unlock()
	c.ID = len(cc.courses) + 1
	cc.courses = append(cc.courses, c)
	return c
}

func (cc *courseCatalog) byID(id int) (Course, bool) {
	cc.mu.Lock()
	defer cc.mu.Unlock()
	if id < 1 || id > len(cc.courses) {
		return Course{}, false
	}
	return cc.courses[id-1], true
}

func (cc *courseCatalog) all() []Course {
	cc.mu.Lock()
	defer cc.mu.Unlock()
	return append([]Course(nil), cc.courses...)
}
