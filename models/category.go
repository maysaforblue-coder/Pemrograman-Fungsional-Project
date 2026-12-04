package models

type Category struct {
	Name     string
	Foods    []Food
	Children []Category
}
