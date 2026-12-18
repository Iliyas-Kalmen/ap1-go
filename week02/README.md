# Week 2 - Modeling a Catalog in Go

The catalog uses a slice to store books in insertion order.
A map is used to find books quickly by their ID.
The map stores indexes instead of copies to avoid data duplication.
A map lookup takes O(1) time on average, while searching through
a slice takes O(n) time.