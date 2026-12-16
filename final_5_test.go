package main

import (
	"testing"
)

func TestNewPlayer(t *testing.T) {
	tests := []struct {
		Name           string
		player         Player
		expectedRating float64
	}{
		{
			Name:           "No miss boy",
			player:         NewPlayer("no miss boy", 10, 0, 7),
			expectedRating: 13.5,
		},
		{
			Name:           "no assist girl",
			player:         NewPlayer("no assist girl", 21, 10, 0),
			expectedRating: 2.1,
		},
		{
			Name:           "no goals dumb",
			player:         NewPlayer("no goals dumb", 0, 50, 20),
			expectedRating: 0.2,
		},
	}
	for _, val := range tests {
		t.Run(val.Name, func(t *testing.T) {
			if val.expectedRating != val.player.Rating {
				t.Errorf("this rating %f is not %f", val.player.Rating, val.expectedRating)
			}
		})
	}
}
