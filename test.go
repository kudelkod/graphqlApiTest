package test

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// GraphQL структуры запросов и ответов
type GraphQLRequest struct {
	Query string `json:"query"`
}

// Category структуры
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

// Image структура
type PageImage struct {
	Image string `json:"image"`
}

// Product структуры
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

type GraphQLError struct {
	Message string `json:"message"`
}

// YML структуры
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

const (
	apiURL    = "https://demo.beseller.com/graphql?token=c2b05afc61b8d243e0c10b46a677cbf4eb98d09c"
	shopURL   = "https://demo.beseller.com"
	batchSize = 100 // Получаем по 100 товаров за раз
)

func main() {
	log.Println("Starting YML generation...")

	// Получаем категории с иерархией
	categories, err := getCategoriesWithHierarchy()
	if err != nil {
		log.Fatalf("Error getting categories: %v", err)
	}
	log.Printf("Retrieved %d categories", len(categories))

	// Получаем товары с пагинацией
	allProducts, err := getAllProductsWithPagination()
	if err != nil {
		log.Fatalf("Error getting products: %v", err)
	}
	log.Printf("Retrieved %d total products", len(allProducts))

	// Фильтруем только товары со статусом 1 (новинки)
	var filteredProducts []Product
	for _, product := range allProducts {
		if product.StatusID == 1 {
			filteredProducts = append(filteredProducts, product)
		}
	}
	log.Printf("Filtered to %d new products (statusId=1)", len(filteredProducts))

	// Создаем YML структуру
	ymlCatalog := createYMLCatalog(categories, filteredProducts)

	// Генерируем XML
	output, err := xml.MarshalIndent(ymlCatalog, "", "  ")
	if err != nil {
		log.Fatalf("Error marshaling XML: %v", err)
	}

	// Добавляем XML header
	xmlOutput := []byte(xml.Header + string(output))

	// Записываем в файл
	err = os.WriteFile("yandex-market.yml", xmlOutput, 0644)
	if err != nil {
		log.Fatalf("Error writing file: %v", err)
	}

	log.Println("YML file generated successfully: yandex-market.yml")
}

func getCategoriesWithHierarchy() ([]Category, error) {
	query := GraphQLRequest{
		Query: `query FilterCategory { 
			filterCategory { 
				id 
				name 
				parentCategory {
					id
					name
				}
			} 
		}`,
	}

	var response CategoryResponse
	err := makeGraphQLRequest(query, &response)
	if err != nil {
		return nil, err
	}

	if len(response.Errors) > 0 {
		return nil, fmt.Errorf("GraphQL errors: %v", response.Errors)
	}

	return response.Data.FilterCategory, nil
}

// getAllProductsWithPagination получает все товары с пагинацией
func getAllProductsWithPagination() ([]Product, error) {
	var allProducts []Product
	offset := 0

	for {
		log.Printf("Fetching products batch: offset=%d, limit=%d", offset, batchSize)

		products, err := getProductsBatch(offset, batchSize)
		if err != nil {
			return nil, err
		}

		if len(products) == 0 {
			log.Printf("No more products to fetch")
			break
		}

		allProducts = append(allProducts, products...)
		log.Printf("Fetched %d products in this batch, total so far: %d", len(products), len(allProducts))

		// Если получили меньше чем batchSize, значит это последняя страница
		if len(products) < batchSize {
			break
		}

		offset += batchSize

		// Небольшая пауза между запросами чтобы не перегружать API
		time.Sleep(100 * time.Millisecond)
	}

	return allProducts, nil
}

// getProductsBatch получает одну пачку товаров
func getProductsBatch(offset, limit int) ([]Product, error) {
	query := GraphQLRequest{
		Query: fmt.Sprintf(`query FilterProduct { 
			filterProduct(first: %d, offset: %d) { 
				id 
				name 
				price 
				oldPrice 
				statusId 
				vendorCode
				images {
					image
				}
				category {
					id
				}
			} 
		}`, limit, offset),
	}

	var response ProductResponse
	err := makeGraphQLRequest(query, &response)
	if err != nil {
		return nil, err
	}

	if len(response.Errors) > 0 {
		return nil, fmt.Errorf("GraphQL errors: %v", response.Errors)
	}

	return response.Data.FilterProduct, nil
}

func makeGraphQLRequest(query GraphQLRequest, result interface{}) error {
	client := &http.Client{Timeout: 30 * time.Second}

	jsonData, err := json.Marshal(query)
	if err != nil {
		return fmt.Errorf("error marshaling query: %v", err)
	}

	req, err := http.NewRequest("POST", apiURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("error creating request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("error making request: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("error reading response: %v", err)
	}

	err = json.Unmarshal(body, result)
	if err != nil {
		return fmt.Errorf("error parsing response: %v", err)
	}

	return nil
}

// getFullImageURL формирует полный URL для картинки
func getFullImageURL(imagePath string) string {
	if imagePath == "" {
		return ""
	}

	// Если уже полный URL - возвращаем как есть
	if strings.HasPrefix(imagePath, "http") {
		return imagePath
	}

	// Формируем полный URL по фиксированному пути
	return fmt.Sprintf("%s/pics/items/%s", shopURL, imagePath)
}

func createYMLCatalog(categories []Category, products []Product) YMLCatalog {
	// Создаем категории
	var ymlCategories []YMLCategory

	for _, cat := range categories {
		ymlCat := YMLCategory{
			ID:   strconv.Itoa(cat.ID),
			Name: cleanCategoryName(cat.Name),
		}

		if cat.ParentCategory != nil {
			ymlCat.ParentID = strconv.Itoa(cat.ParentCategory.ID)
		}

		ymlCategories = append(ymlCategories, ymlCat)
	}

	// Создаем офферы
	offers := make([]Offer, len(products))
	for i, product := range products {
		// Формируем полный URL для первого изображения, если есть
		var pictureURL string
		if len(product.Images) > 0 && product.Images[0].Image != "" {
			pictureURL = getFullImageURL(product.Images[0].Image)
		}

		// Создаем оффер
		offer := Offer{
			ID:         strconv.Itoa(product.ID),
			Price:      product.Price,
			CategoryID: strconv.Itoa(product.Category.ID),
			Name:       cleanProductName(product.Name),
		}

		// Добавляем oldprice только если он есть и больше 0
		if product.OldPrice > 0 {
			offer.OldPrice = product.OldPrice
		}

		// Добавляем picture только если есть
		if pictureURL != "" {
			offer.Picture = pictureURL
		}

		// Добавляем barcode только если есть vendorCode
		if product.VendorCode != "" {
			offer.Barcode = product.VendorCode
		}

		offers[i] = offer
	}

	return YMLCatalog{
		Date: time.Now().Format("2006-01-02 15:04"),
		Shop: ShopSimple{
			Categories: Categories{
				Category: ymlCategories,
			},
			Offers: Offers{
				Offer: offers,
			},
		},
	}
}

func cleanCategoryName(name string) string {
	cleaned := strings.TrimSpace(name)
	cleaned = strings.Join(strings.Fields(cleaned), " ")
	return cleaned
}

func cleanProductName(name string) string {
	cleaned := strings.TrimSpace(name)
	cleaned = strings.Join(strings.Fields(cleaned), " ")
	if len(cleaned) > 120 {
		cleaned = cleaned[:117] + "..."
	}
	return cleaned
}
