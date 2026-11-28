package dto

type CollectionGroup struct {
	Collection CollectionData
	Links      []RedirectionData
}

type BoardViewData struct {
	PageTitle          string
	ProfileName        string
	ProfileInitial     string
	UncategorizedLinks []RedirectionData
	Collections        []CollectionGroup
	AllCollections     []CollectionData
	TotalLinks         int
	TotalClicks        uint
	ErrorMsg           string
}

type LoginViewData struct {
	PageTitle      string
	ProfileName    string
	ProfileInitial string
	ErrorMsg       string
}
