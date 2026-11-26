package dto

type CollectionGroup struct {
	Collection CollectionData
	Links      []RedirectionData
}

type BoardViewData struct {
	UncategorizedLinks []RedirectionData
	Collections        []CollectionGroup
	AllCollections     []CollectionData
	TotalLinks         int
	TotalClicks        uint
	ErrorMsg           string
}
