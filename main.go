package main

import (
  "gorm.io/gorm"
)

type Book struct {
  gorm.Model
  Name        string `json:"name"`
  Author      string `json:"author"`
  Description string `json:"description"`
  PublisherID uint
  Publisher   Publisher
  Authors     []Author `gorm:"many2many:author_books;"`
}

type Publisher struct {
  gorm.Model
  Details string
  Name    string
}

type Author struct {
  gorm.Model
  Name  string
  Books []Book `gorm:"many2many:author_books;"`
}

type AuthorBook struct {
  AuthorID uint
  Author   Author
  BookID   uint
  Book     Book
}