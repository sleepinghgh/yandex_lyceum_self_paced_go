package main

import (
	"cmp"
	"slices"
)

type Player struct {
	Name    string
	Goals   int
	Misses  int
	Assists int
	Rating  float64
}

func (p *Player) calculateRating() {
	switch p.Misses {
	case 0:
		p.Rating = float64(p.Goals) + float64(p.Assists)/2
	default:
		p.Rating = (float64(p.Goals) + float64(p.Assists)/2) / float64(p.Misses)
	}
}
func NewPlayer(name string, goals, misses, assists int) Player {
	p := Player{Name: name, Goals: goals, Misses: misses, Assists: assists}
	p.calculateRating()
	return p
}
func goalsSort(players []Player) []Player {
	slices.SortFunc(players, func(a, b Player) int {
		if b.Rating == a.Rating {
			return cmp.Compare(a.Name, b.Name)
		}
		return cmp.Compare(b.Goals, a.Goals)
	})
	return players
}
func ratingSort(players []Player) []Player {
	slices.SortFunc(players, func(a, b Player) int {
		if b.Rating == a.Rating {
			return cmp.Compare(a.Name, b.Name)
		}
		return cmp.Compare(b.Rating, a.Rating)
	})
	return players
}
func gmSort(players []Player) []Player {
	slices.SortFunc(players, func(a, b Player) int {
		if b.Rating == a.Rating {
			return cmp.Compare(a.Name, b.Name)
		}
		if a.Misses != 0 && b.Misses != 0 {
			return cmp.Compare(float64(b.Goals)/float64(b.Misses), float64(a.Goals)/float64(a.Misses))
		}
		return cmp.Compare(b.Goals, a.Goals)
	})
	return players
}
