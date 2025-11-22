package domain

import (
	"encoding/xml"
)

type GraphQLRequest struct {
	Query string `json:"query"`
}

type GraphQLError struct {
	Message string `json:"message"`
}

type Category struct {
	ID             int       `json:"id"`
	Name           string    `json:"name"`
	ParentCategory *Category `json:"parentCategory"`
}

type CategoryResponse struct {
	Data struct {
		FilterCategory []Category `json:"filterCategory"`
	} `json:"data"`
	Errors []GraphQLError `json:"errors,omitempty"`
}

type PageImage struct {
	Image string `json:"image"`
}

type Product struct {
	ID       int         `json:"id"`
	Name     string      `json:"name"`
	Price    float64     `json:"price"`
	OldPrice float64     `json:"oldPrice"`
	StatusID int         `json:"statusId"`
	Images   []PageImage `json:"images"`
	Category struct {
		ID int `json:"id"`
	} `json:"category"`
	VendorCode string `json:"vendorCode"`
}

type ProductResponse struct {
	Data struct {
		FilterProduct []Product `json:"filterProduct"`
	} `json:"data"`
	Errors []GraphQLError `json:"errors,omitempty"`
}

type YMLCatalog struct {
	XMLName xml.Name   `xml:"yml_catalog"`
	Date    string     `xml:"date,attr"`
	Shop    ShopSimple `xml:"shop"`
}

type ShopSimple struct {
	Categories Categories `xml:"categories"`
	Offers     Offers     `xml:"offers"`
}

type Categories struct {
	Category []YMLCategory `xml:"category"`
}

type YMLCategory struct {
	ID       string `xml:"id,attr"`
	ParentID string `xml:"parentId,attr,omitempty"`
	Name     string `xml:",chardata"`
}

type Offers struct {
	Offer []Offer `xml:"offer"`
}

type Offer struct {
	ID         string  `xml:"id,attr"`
	Price      float64 `xml:"price"`
	OldPrice   float64 `xml:"oldprice,omitempty"`
	CategoryID string  `xml:"categoryId"`
	Picture    string  `xml:"picture,omitempty"`
	Name       string  `xml:"name"`
	Barcode    string  `xml:"barcode,omitempty"`
}

type FileWriter interface {
	SaveYMLFile(data []byte, filename string) error
}

type APIProvider interface {
	GetCategoriesBatch(offset, limit int) ([]Category, error)
	GetProductsBatch(offset, limit int) ([]Product, error)
}
