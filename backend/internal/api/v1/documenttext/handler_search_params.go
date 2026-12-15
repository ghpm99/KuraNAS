package documenttext

const searchSortRelevance = "relevance"

func isSearchSortValid(rawSort string) bool {
	return rawSort == "" || rawSort == searchSortRelevance
}

func isSearchOrderValid(rawOrder string) bool {
	return rawOrder == "" || rawOrder == OrderDescending
}
