package main

import (
	"catalogapp/catalog"
	"errors"
	"fmt"
)

type Book = catalog.Book

func show(f catalog.Finder, id int) {
	b, err := f.FindByID(id)

	if errors.Is(err, catalog.ErrNotFound) {
		fmt.Println("not found:", id)
		return
	}

	if err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Println("found:", b)
}

type fakeFinder struct{}

func (fakeFinder) FindByID(id int) (Book, error) {
	return Book{ID: id, Title: "Test Book", Author: "Nobody", Year: 2000}, nil
}

// B1
type Member struct {
	ID    int
	Name  string
	Email string
}

// I1
type Shelf struct {
	titles []string
}

func (s *Shelf) Add(t string) {
	s.titles = append(s.titles, t)
}

// I2
func byAuthor(books []Book) map[string][]Book {
	result := make(map[string][]Book)

	for _, b := range books {
		result[b.Author] = append(result[b.Author], b)
	}

	return result
}

// I4
type emptyFinder struct{}

func (emptyFinder) FindByID(id int) (Book, error) {
	return Book{}, catalog.ErrNotFound
}

func main() {
	c := catalog.New()

	books := []Book{
		{ID: 1, Title: "Learning Go", Author: "Jon Bodner", Year: 2024},
		{ID: 2, Title: "Let's Go", Author: "Alex Edwards", Year: 2022},
		{ID: 3, Title: "Let's Go Further", Author: "Alex Edwards", Year: 2022},
		{ID: 1, Title: "Duplicate", Author: "Someone", Year: 2020},
	}

	for _, b := range books {
		err := c.Add(b)

		if err != nil {
			fmt.Println("error:", err)
		}
	}

	fmt.Println("Books in catalog:", c.Len())

	for _, b := range c.All() {
		fmt.Println(b)
	}

	show(c, 2)
	show(c, 42)

	_, err := c.FindByID(42)
	fmt.Println(errors.Is(err, catalog.ErrNotFound))

	show(fakeFinder{}, 7)

	// B1
	m1 := Member{ID: 1, Name: "Aigerim", Email: "a@gmail.com"}

	var m2 Member
	m2.ID = 2
	m2.Name = "Daniyar"
	m2.Email = "d@gmail.com"

	fmt.Printf("%+v\n", m1)
	fmt.Printf("%+v\n", m2)

	// B2
	s := make([]int, 0, 3)
	s = append(s, 1, 2)
	t := append(s, 3)
	u := append(t, 4)

	fmt.Println(len(s), cap(s), len(t), cap(t), len(u), cap(u))

	// B3
	scores := map[string]int{
		"aigerim": 0,
		"daniyar": 85,
	}

	for _, name := range []string{"aigerim", "daniyar", "timur"} {
		score, ok := scores[name]

		if !ok {
			fmt.Println(name, "no such student")
		} else if score == 0 {
			fmt.Println(name, "score 0 (present)")
		} else {
			fmt.Println(name, "score", score)
		}
	}

	// B4
	counts := make(map[int]int)

	for _, b := range c.All() {
		counts[b.Year]++
	}

	fmt.Println("Books from 2022:", counts[2022])

	// I1
	sh := Shelf{}
	sh.Add("Go")
	fmt.Println(len(sh.titles))

	// I2
	groups := byAuthor(c.All())

	for _, b := range groups["Alex Edwards"] {
		fmt.Println(b.Title)
	}

	// I3
	nums := []int{1, 2, 3, 4}
	a := nums[:2]
	a = append(a, 99)
	fmt.Println(nums)

	// I4
	show(emptyFinder{}, 42)

	// A1
	c.Rename(1, "Updated Go")
	show(c, 1)

	// A2
	fmt.Println(c.Search("go"))

	// A3
	c.Remove(2)
	show(c, 3)

	// A4
	sc := catalog.NewSliceCatalog(c.All())
	show(sc, 3)
}
