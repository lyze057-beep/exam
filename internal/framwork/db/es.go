package db

import (
	"fmt"

	"github.com/elastic/go-elasticsearch/v7"
)

var EsClient *elasticsearch.Client

func InitEs() {
	var err error
	cfg := elasticsearch.Config{
		Addresses: []string{
			"http://115.190.45.90:9200",
		},
	}
	EsClient, err = elasticsearch.NewClient(cfg)
	if err != nil {
		panic(err)
	}
	response, err := EsClient.Info()
	if err != nil {
		panic(err)
		return
	}
	response.Body.Close()
	fmt.Printf("%#v\n", response)
}
