package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseCSV_Success(t *testing.T) {
	input := "id,title,description,filename\n001,First,Desc one,P001.jpg\n002,Second,Desc two,P002.png\n"
	rows, err := parseCSV(strings.NewReader(input))
	require.NoError(t, err)
	require.Len(t, rows, 2)
	assert.Equal(t, "001", rows[0].ExternalID)
	assert.Equal(t, "First", rows[0].Title)
	assert.Equal(t, "Desc one", rows[0].Description)
	assert.Equal(t, "P001.jpg", rows[0].Filename)
	assert.Equal(t, "P002.png", rows[1].Filename)
}

func TestParseCSV_MissingRequiredColumn(t *testing.T) {
	input := "id,title,description\n001,First,Desc\n"
	_, err := parseCSV(strings.NewReader(input))
	assert.ErrorContains(t, err, `missing required column: "filename"`)
}

func TestParseCSV_ExtraColumnsIgnored(t *testing.T) {
	input := "id,title,description,filename,points\n001,First,Desc,P001.jpg,100\n"
	rows, err := parseCSV(strings.NewReader(input))
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, "P001.jpg", rows[0].Filename)
}

func TestParseCSV_EmptyFile(t *testing.T) {
	_, err := parseCSV(strings.NewReader(""))
	assert.Error(t, err)
}

func TestParseCSV_HeadersOnlyCaseInsensitive(t *testing.T) {
	input := "ID,Title,Description,Filename\n001,First,Desc,P001.jpg\n"
	rows, err := parseCSV(strings.NewReader(input))
	require.NoError(t, err)
	require.Len(t, rows, 1)
	assert.Equal(t, "P001.jpg", rows[0].Filename)
}
