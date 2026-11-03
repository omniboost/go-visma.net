package vismanet_test

import (
	"context"
	"encoding/json"
	"log"
	"testing"
)

func TestDimensionGet(t *testing.T) {
	req := client.NewDimensionGet()
	req.PathParams().DimensionID = "CUSTOMER"
	resp, err := req.Do(context.Background())
	if err != nil {
		t.Error(err)
	}

	b, _ := json.MarshalIndent(resp, "", "  ")
	log.Println(string(b))
}
