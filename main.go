package main

import (
	"flag"
	"log"
	"time"

	"github.com/meharifiti/full-text-search-engine/utils"
)

func main() {
	var dumpPath, query string

	flag.StringVar(&dumpPath, "p", "enwiki-20210820-abstract1.xml.gz", "wiki abstract dump path")
	flag.StringVar(&query, "q", "small wild cat", "search query")
	flag.Parse()

	log.Println("Full text search is in progress")

	start := time.Now()
	docs, err := utils.LoadDocuments(dumpPath)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Loaded %d documents in %v", len(docs), time.Since(start))

	start = time.Now()
	idx := make(utils.Index)
	idx.Add(docs)
	log.Printf("Indexed %d documents in %v", len(docs), time.Since(start))

	start = time.Now()
	searchIDs := idx.Search(query)
	log.Printf("search found %d documents in %v", len(searchIDs), time.Since(start))

	for _, id := range searchIDs {
		doc := docs[id]
		log.Printf("%d\t %s\n", id, doc.Text)
	}

}
