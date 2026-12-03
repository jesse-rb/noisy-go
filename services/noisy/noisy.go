package noisy

import (
	"crypto/rand"
	"fmt"
	"image"
	"image/color"
	"math"
	"math/big"
	"strings"
)

type Service struct {
}

func NewService() *Service {
	return &Service{}
}

func (s Service) RandomString(length int, alphabet *string) (string, error) {
	if alphabet == nil {
		v := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
		alphabet = &v
	}

	alphabetLen := len(*alphabet)

	maxInt64 := math.MaxInt64
	minInt64 := math.MinInt64
	// Ensure alphabet length is not too big
	if alphabetLen < minInt64 || alphabetLen >= maxInt64 {
		return "", fmt.Errorf("alphabet length (l) must be: %v <= l < %v", minInt64, maxInt64)
	}

	maxRandomNum := big.NewInt(int64(alphabetLen) - 1)

	var randomString strings.Builder

	for range length {
		randomNum, err := rand.Int(rand.Reader, maxRandomNum)
		if err != nil {
			return "", err
		}

		randomString.WriteString(string([]rune(*alphabet)[randomNum.Int64()]))
	}

	return randomString.String(), nil
}

func (s Service) RandomImageData(width int, height int) (*image.RGBA, error) {
	buf := make([]byte, width*height*3)
	_, err := rand.Read(buf)
	if err != nil {
		return nil, err
	}

	img := image.NewRGBA(image.Rect(0, 0, width, height))

	// Fill pixels using the data
	for i := 0; i < width*height; i++ {
		x := i % width
		y := i / width

		r := buf[i*3]
		g := buf[i*3+1]
		b := buf[i*3+2]

		rgb := color.RGBA{r, g, b, 255}
		img.Set(x, y, rgb)
	}

	return img, nil
}

func (s Service) RandomImageDataGrayScale(width int, height int) (*image.RGBA, error) {
	buf := make([]byte, width*height)
	_, err := rand.Read(buf)
	if err != nil {
		return nil, err
	}

	img := image.NewRGBA(image.Rect(0, 0, width, height))

	// Fill pixels using the data
	for i := 0; i < width*height; i++ {
		x := i % width
		y := i / width

		r := buf[i]
		g := r
		b := r

		rgb := color.RGBA{r, g, b, 255}
		img.Set(x, y, rgb)
	}

	return img, nil
}
