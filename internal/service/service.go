package service

import (
	"encoding/xml"
	"fmt"
	"grphqlApi/internal/config"
	"grphqlApi/internal/domain"
	"strconv"
	"strings"
	"time"
)

type YMLService struct {
	config      *config.Config
	apiProvider domain.APIProvider
	writer      domain.FileWriter
}

func NewYMLService(cfg *config.Config, apiProvider domain.APIProvider, fileWriter domain.FileWriter) *YMLService {
	return &YMLService{
		config:      cfg,
		apiProvider: apiProvider,
		writer:      fileWriter,
	}
}

func (s *YMLService) GenerateYML() error {
	catCh := make(chan []domain.Category)
	prCh := make(chan []domain.Product)

	defer close(catCh)
	defer close(prCh)

	go s.getAllCategoriesWithPagination(catCh)
	go s.getAllProductsWithPagination(prCh)
	categories := <-catCh
	products := <-prCh

	filteredProducts := s.filterNewProducts(products)
	ymlCatalog := s.createYMLCatalog(categories, filteredProducts)

	output, err := xml.MarshalIndent(ymlCatalog, "", "  ")
	if err != nil {
		return fmt.Errorf("error marshaling XML: %v", err)
	}

	xmlOutput := []byte(xml.Header + string(output))

	if err := s.writer.SaveYMLFile(xmlOutput, s.config.FileName); err != nil {
		return fmt.Errorf("error saving YML file: %v", err)
	}

	return nil
}

func (s *YMLService) getAllProductsWithPagination(prCh chan []domain.Product) {
	var allProducts []domain.Product
	offset := 0

	for {
		products, err := s.apiProvider.GetProductsBatch(offset, s.config.BatchSize)
		if err != nil {
			fmt.Println("error getting products", err)
		}

		if len(products) == 0 {
			break
		}

		allProducts = append(allProducts, products...)
		if len(products) < s.config.BatchSize {
			break
		}

		offset += s.config.BatchSize
		time.Sleep(100 * time.Millisecond)
	}

	prCh <- allProducts
}

func (s *YMLService) getAllCategoriesWithPagination(catCh chan []domain.Category) {
	var allCategories []domain.Category
	offset := 0

	for {
		categories, err := s.apiProvider.GetCategoriesBatch(offset, s.config.BatchSize)
		if err != nil {
			fmt.Println("error getting categories", err)
		}

		if len(categories) == 0 {
			break
		}

		allCategories = append(allCategories, categories...)

		if len(categories) < s.config.BatchSize {
			break
		}

		offset += s.config.BatchSize
		time.Sleep(100 * time.Millisecond)
	}

	catCh <- allCategories
}

func (s *YMLService) filterNewProducts(products []domain.Product) []domain.Product {
	var filtered []domain.Product
	for _, product := range products {
		if product.StatusID == 1 {
			filtered = append(filtered, product)
		}
	}
	return filtered
}

func (s *YMLService) createYMLCatalog(categories []domain.Category, products []domain.Product) domain.YMLCatalog {
	ymlCategories := s.createYMLCategories(categories)
	offers := s.createOffers(products)

	return domain.YMLCatalog{
		Date: time.Now().Format("2000-01-00 00:00"),
		Shop: domain.ShopSimple{
			Categories: domain.Categories{
				Category: ymlCategories,
			},
			Offers: domain.Offers{
				Offer: offers,
			},
		},
	}
}

func (s *YMLService) createYMLCategories(categories []domain.Category) []domain.YMLCategory {
	var ymlCategories []domain.YMLCategory

	for _, cat := range categories {
		ymlCat := domain.YMLCategory{
			ID:   strconv.Itoa(cat.ID),
			Name: cat.Name,
		}

		if cat.ParentCategory != nil {
			ymlCat.ParentID = strconv.Itoa(cat.ParentCategory.ID)
		}

		ymlCategories = append(ymlCategories, ymlCat)
	}

	return ymlCategories
}

func (s *YMLService) createOffers(products []domain.Product) []domain.Offer {
	offers := make([]domain.Offer, len(products))

	for i, product := range products {
		offer := domain.Offer{
			ID:         strconv.Itoa(product.ID),
			Price:      product.Price,
			CategoryID: strconv.Itoa(product.Category.ID),
			Name:       product.Name,
		}

		if product.OldPrice > 0 {
			offer.OldPrice = product.OldPrice
		}

		if pictureURL := s.getFullImageURL(product); pictureURL != "" {
			offer.Picture = pictureURL
		}

		if product.VendorCode != "" {
			offer.Barcode = product.VendorCode
		}

		offers[i] = offer
	}

	return offers
}

func (s *YMLService) getFullImageURL(product domain.Product) string {
	if len(product.Images) == 0 || product.Images[0].Image == "" {
		return ""
	}

	imagePath := product.Images[0].Image
	if strings.HasPrefix(imagePath, "http") {
		return imagePath
	}

	return fmt.Sprintf("%s/pics/items/%s", s.config.ShopUrl, imagePath)
}
