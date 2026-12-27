package historical

type KILDNEDN16CausalExample struct {
	ID    string
	Label string
}

func KILDNEDN16_AssociationOnlyExample() KILDNEDN16CausalExample {
	return KILDNEDN16CausalExample{
		ID:    "KILDNEDN16-001",
		Label: "association-only",
	}
}

func KILDNEDN16_IdentifiableTrialExample() KILDNEDN16CausalExample {
	return KILDNEDN16CausalExample{
		ID:    "KILDNEDN16-002",
		Label: "identifiable",
	}
}

func KILDNEDN16_ColliderExample() KILDNEDN16CausalExample {
	return KILDNEDN16CausalExample{
		ID:    "KILDNEDN16-003",
		Label: "inconclusive",
	}
}

func KILDNEDN16_CompleteExample() []KILDNEDN16CausalExample {
	return []KILDNEDN16CausalExample{
		KILDNEDN16_AssociationOnlyExample(),
		KILDNEDN16_IdentifiableTrialExample(),
		KILDNEDN16_ColliderExample(),
	}
}
