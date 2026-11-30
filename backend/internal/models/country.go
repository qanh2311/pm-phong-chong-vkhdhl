
package models

type CountryResponse struct {
	ID       int64   `json:"id"`
	Code     string  `json:"code"`
	Name     string  `json:"name"`
	NameEn   *string `json:"name_en"`
	IsActive bool    `json:"is_active"`
}

type CreateCountryRequest struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	NameEn   string `json:"name_en"`
	IsActive *bool  `json:"is_active"`
}
