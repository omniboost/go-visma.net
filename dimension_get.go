package vismanet

import (
	"context"
	"net/http"
	"net/url"

	"github.com/omniboost/go-visma.net/utils"
)

// NewDimensionGet returns a request for GET /controller/api/v1/dimension/{id}:
// the definition of one segmented key (CUSTOMER, VENDOR, SUBACCOUNT, …) with
// its segments and their lengths.
func (c *Client) NewDimensionGet() DimensionGet {
	r := DimensionGet{
		client:  c,
		method:  http.MethodGet,
		headers: http.Header{},
	}

	r.queryParams = r.NewQueryParams()
	r.pathParams = r.NewPathParams()
	r.requestBody = r.NewRequestBody()
	return r
}

type DimensionGet struct {
	client      *Client
	queryParams *DimensionGetQueryParams
	pathParams  *DimensionGetPathParams
	method      string
	headers     http.Header
	requestBody DimensionGetBody
}

func (r DimensionGet) NewQueryParams() *DimensionGetQueryParams {
	return &DimensionGetQueryParams{}
}

type DimensionGetQueryParams struct {
}

func (p DimensionGetQueryParams) ToURLValues() (url.Values, error) {
	encoder := utils.NewSchemaEncoder()
	params := url.Values{}

	err := encoder.Encode(p, params)
	if err != nil {
		return params, err
	}

	return params, nil
}

func (r *DimensionGet) QueryParams() *DimensionGetQueryParams {
	return r.queryParams
}

func (r DimensionGet) NewPathParams() *DimensionGetPathParams {
	return &DimensionGetPathParams{}
}

type DimensionGetPathParams struct {
	DimensionID string `schema:"dimension_id"`
}

func (p *DimensionGetPathParams) Params() map[string]string {
	return map[string]string{
		"dimension_id": p.DimensionID,
	}
}

func (r *DimensionGet) PathParams() *DimensionGetPathParams {
	return r.pathParams
}

func (r *DimensionGet) PathParamsInterface() PathParams {
	return r.pathParams
}

func (r *DimensionGet) SetMethod(method string) {
	r.method = method
}

func (r *DimensionGet) Method() string {
	return r.method
}

func (r DimensionGet) NewRequestBody() DimensionGetBody {
	return DimensionGetBody{}
}

type DimensionGetBody struct {
}

func (r *DimensionGet) RequestBody() *DimensionGetBody {
	return nil
}

func (r *DimensionGet) RequestBodyInterface() interface{} {
	return nil
}

func (r *DimensionGet) SetRequestBody(body DimensionGetBody) {
	r.requestBody = body
}

func (r *DimensionGet) NewResponseBody() *DimensionGetResponseBody {
	return &DimensionGetResponseBody{}
}

type DimensionGetResponseBody Dimension

// Dimension is a segmented key definition (window CS202000). Length is the
// maximum total length of an id; a value may be shorter.
type Dimension struct {
	ID          string             `json:"id"`
	Length      int                `json:"length"`
	Description string             `json:"description"`
	Segments    []DimensionSegment `json:"segments"`
}

type DimensionSegment struct {
	InternalID    string                  `json:"internalId"`
	SegmentID     int                     `json:"segmentId"`
	Description   string                  `json:"description"`
	Length        int                     `json:"length"`
	Validate      bool                    `json:"validate"`
	IsAutoNumber  bool                    `json:"isAutoNumber"`
	ConsolNumChar int                     `json:"consolNumChar"`
	ConsolOrder   int                     `json:"consolOrder"`
	LastModified  string                  `json:"lastModified"`
	SegmentValues []DimensionSegmentValue `json:"segmentValues"`
}

type DimensionSegmentValue struct {
	InternalID   string `json:"internalId"`
	SegmentID    int    `json:"segmentId"`
	ValueID      string `json:"valueId"`
	Description  string `json:"description"`
	Active       bool   `json:"active"`
	LastModified string `json:"lastModified"`
}

func (r *DimensionGet) URL() *url.URL {
	u := r.client.GetEndpointURL("/controller/api/v1/dimension/{{.dimension_id}}", r.PathParams())
	return &u
}

func (r *DimensionGet) Do(ctx context.Context) (DimensionGetResponseBody, error) {
	// Create http request
	req, err := r.client.NewRequest(ctx, r)
	if err != nil {
		return *r.NewResponseBody(), err
	}

	// Process query parameters
	err = utils.AddQueryParamsToRequest(r.QueryParams(), req, false)
	if err != nil {
		return *r.NewResponseBody(), err
	}

	responseBody := r.NewResponseBody()
	_, err = r.client.Do(req, responseBody)
	return *responseBody, err
}
