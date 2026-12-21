package bar

import "testing"

func hasOptional(cfg Config) (pet, kaomoji bool) {
	for _, items := range [][]Item{Items(cfg, nil), BottomItems(cfg, nil)} {
		for _, it := range items {
			switch it.(type) {
			case *Pet:
				pet = true
			case *Kaomoji:
				kaomoji = true
			}
		}
	}
	return pet, kaomoji
}

func TestOptionalItemsDefaultOn(t *testing.T) {
	if pet, kaomoji := hasOptional(Config{}); !pet || !kaomoji {
		t.Errorf("pet=%v kaomoji=%v", pet, kaomoji)
	}
}

func TestOptionalItemsCanBeDisabled(t *testing.T) {
	if pet, kaomoji := hasOptional(Config{NoPet: true, NoKaomoji: true}); pet || kaomoji {
		t.Errorf("pet=%v kaomoji=%v", pet, kaomoji)
	}
}
