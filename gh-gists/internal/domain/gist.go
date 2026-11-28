package domain

import "time"

type GistFile struct {
	Filename  string `json:"filename"`
	Language  string `json:"language"`
	Size      int64  `json:"size"`
	Truncated bool   `json:"truncated"`
	RawURL    string `json:"raw_url"`
	Content   string `json:"content,omitempty"`
}

type GistRow struct {
	ID              string     `json:"id"`
	Description     string     `json:"description"`
	Public          bool       `json:"public"`
	FileCount       int        `json:"file_count"`
	PrimaryFilename string     `json:"primary_filename"`
	Files           []GistFile `json:"files"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	HTMLURL         string     `json:"html_url"`
}

func (g GistRow) Visibility() string {
	if g.Public {
		return "public"
	}
	return "secret"
}

func (g GistRow) DisplayTitle() string {
	if g.PrimaryFilename != "" {
		return g.PrimaryFilename
	}
	if g.Description != "" {
		return g.Description
	}
	return g.ID
}
