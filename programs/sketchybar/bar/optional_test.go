package bar

import "testing"

func TestOptionalItemsAreOffByDefault(t *testing.T) {
	for _, items := range [][]Item{Items(Config{}, nil), BottomItems(Config{}, nil)} {
		for _, it := range items {
			switch it.(type) {
			case *Pet, *Kaomoji:
				t.Errorf("unexpected %T without options", it)
			}
		}
	}
}

func TestOptionalItemsAppearWhenEnabled(t *testing.T) {
	var pet, kaomoji bool
	for _, it := range BottomItems(Config{Pet: true}, nil) {
		_, ok := it.(*Pet)
		pet = pet || ok
	}
	for _, it := range Items(Config{Kaomoji: true}, nil) {
		_, ok := it.(*Kaomoji)
		kaomoji = kaomoji || ok
	}
	if !pet || !kaomoji {
		t.Errorf("pet=%v kaomoji=%v", pet, kaomoji)
	}
}
