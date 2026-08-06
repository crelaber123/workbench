package paging

const ListLimit = 30

func HasMore(n int) bool { return n >= ListLimit }
