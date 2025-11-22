package service

import (
	"encoding/xml"
	"fmt"
	"grphqlApi/internal/config"
	"grphqlApi/internal/domain"
	"strconv"
	"strings"
	"sync"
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
	var allCategories []domain.Category
	var allProducts []domain.Product

	catCh := make(chan []domain.Category)
	prCh := make(chan []domain.Product)

	var wg sync.WaitGroup
	var mu sync.Mutex

	wg.Add(1)
	go s.getCategories(catCh, &wg)

	wg.Add(1)
	go s.getProducts(prCh, &wg)

	wg.Add(1)
	go func() {
		defer wg.Done()
		for cats := range catCh {
			mu.Lock()
			allCategories = append(allCategories, cats...)
			mu.Unlock()
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for products := range prCh {
			filtered := s.filterNewProducts(products)
			mu.Lock()
			allProducts = append(allProducts, filtered...)
			mu.Unlock()
		}
	}()

	wg.Wait()

	ymlCatalog := s.createYMLCatalog(allCategories, allProducts)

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

func (s *YMLService) getCategories(catCh chan []domain.Category, wg *sync.WaitGroup) {
	defer wg.Done()
	defer close(catCh)
	s.getAllCategoriesWithPagination(catCh)
}
func (s *YMLService) getProducts(prCh chan []domain.Product, wg *sync.WaitGroup) {
	defer wg.Done()
	defer close(prCh)
	s.getAllProductsWithPagination(prCh)
}

func (s *YMLService) getAllProductsWithPagination(prCh chan []domain.Product) {
	offset := 0

	for {
		products, err := s.apiProvider.GetProductsBatch(offset, s.config.BatchSize)
		if err != nil {
			fmt.Println("error getting products", err)
		}

		if len(products) == 0 {
			break
		}

		prCh <- products
		if len(products) < s.config.BatchSize {
			break
		}

		offset += s.config.BatchSize
		time.Sleep(100 * time.Millisecond)
	}
}

func (s *YMLService) getAllCategoriesWithPagination(catCh chan []domain.Category) {
	offset := 0

	for {
		categories, err := s.apiProvider.GetCategoriesBatch(offset, s.config.BatchSize)
		if err != nil {
			fmt.Println("error getting categories", err)
		}

		if len(categories) == 0 {
			break
		}

		catCh <- categories

		if len(categories) < s.config.BatchSize {
			break
		}

		offset += s.config.BatchSize
		time.Sleep(100 * time.Millisecond)
	}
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
