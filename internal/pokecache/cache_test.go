package pokecache

import (
	"testing"
	"time"
)

func TestCache(t *testing.T) {
	// create a new data buffer for a json response
	data := []byte(`{"count":1,"next":null,"previous":null,"results":[{"name":"New York City","url":"https://pokeapi.co/api/v2/location/1/"}]}`)
	cache := NewCache(time.Second * 1, data)
	cache.Add("https://pokeapi.co/api/v2/location/1/", data)
	_, ok := cache.Get("https://pokeapi.co/api/v2/location/1/")
	if !ok {
		t.Errorf("Expected cache to have data")
	}
}