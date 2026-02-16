package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"volvocarretail/config"

	"github.com/PuerkitoBio/goquery"
	log "github.com/sirupsen/logrus"
	"github.com/wbergg/telegram"
	"golang.org/x/net/html"
)

const hashFile = "vehicle_hashes.json"

// Load existing hashes from a file
func loadHashes() map[string]bool {
	hashes := make(map[string]bool)
	data, err := os.ReadFile(hashFile)
	if err == nil {
		json.Unmarshal(data, &hashes)
	}
	return hashes
}

// Save hashes to a file
func saveHashes(hashes map[string]bool) {
	data, err := json.Marshal(hashes)
	if err != nil {
		log.Fatalf("Failed to marshal hashes: %v", err)
	}
	err = os.WriteFile(hashFile, data, 0644)
	if err != nil {
		log.Fatalf("Failed to write hashes file: %v", err)
	}
}

// Generate a hash for a vehicle based on its details
func generateHash(details string) string {
	hasher := sha256.New()
	hasher.Write([]byte(details))
	return hex.EncodeToString(hasher.Sum(nil))
}

func main() {
	var debug_telegram *bool
	var debug_stdout *bool

	// Default flags
	debug_telegram = flag.Bool("debug", false, "Turns on debug for telegram")
	debug_stdout = flag.Bool("stdout", false, "Turns on stdout rather than sending to telegram")
	telegramTest := flag.Bool("telegram-test", false, "Sends a test message to specified telegram channel")
	configFile := flag.String("config-file", "./config/config.json", "Absolute path for config-file")

	flag.Parse()

	// Load config
	config, err := config.LoadConfig(*configFile)
	if err != nil {
		log.Error(err)
		panic("Could not load config, check config/config.json")
	}

	var channel int64
	if !*debug_stdout {
		channel, err = strconv.ParseInt(config.Telegram.TgChannel, 10, 64)
		if err != nil {
			log.Error(err)
			panic("Could not convert Telegram channel to int64")
		}
	}

	// Initiate telegram
	tg := telegram.New(config.Telegram.TgAPIKey, channel, *debug_telegram, *debug_stdout)
	if !*debug_stdout {
		tg.Init(*debug_telegram)
	}

	if *telegramTest {
		tg.SendM("DEBUG: volvocarretail-bot test message")
		// End program after sending message
		os.Exit(0)
	}

	// Load existing hashes
	existingHashes := loadHashes()
	newHashes := make(map[string]bool)

	// Construct URL from config
	baseURL := fmt.Sprintf("https://www.volvocarretail.se/bilar-i-lager/begagnade/volvo/%s", config.Search.Model)

	// Build query parameters
	var params []string
	if config.Search.YearMin != 0 || config.Search.YearMax != 0 {
		params = append(params, fmt.Sprintf("modelYear=%d-%d", config.Search.YearMin, config.Search.YearMax))
	}
	if config.Search.FuelType != "" {
		params = append(params, fmt.Sprintf("fuelType=%s", config.Search.FuelType))
	}
	if config.Search.PriceMin != 0 || config.Search.PriceMax != 0 {
		params = append(params, fmt.Sprintf("price=%d-%d", config.Search.PriceMin, config.Search.PriceMax))
	}
	if config.Search.MileageMin != 0 || config.Search.MileageMax != 0 {
		params = append(params, fmt.Sprintf("mileage=%d-%d", config.Search.MileageMin, config.Search.MileageMax))
	}
	if config.Search.Facility != "" {
		params = append(params, fmt.Sprintf("facility=%s", config.Search.Facility))
	}
	if config.Search.Toggles != "" {
		params = append(params, fmt.Sprintf("toggles=%s", config.Search.Toggles))
	}

	// Combine base URL with parameters
	url := baseURL
	if len(params) > 0 {
		url = baseURL + "?" + strings.Join(params, "&")
	}

	// Fetch the page
	log.Infof("Fetching listing URL: %s", url)
	response, err := http.Get(url)
	if err != nil {
		log.Fatalf("Failed to fetch URL %s: %v", url, err)
	}
	defer response.Body.Close()

	// Check if the response status is OK
	if response.StatusCode != http.StatusOK {
		log.Fatalf("Failed to fetch URL %s: status code %d", url, response.StatusCode)
	}

	// Parse the HTML
	doc, err := goquery.NewDocumentFromReader(response.Body)
	if err != nil {
		log.Fatalf("Failed to parse HTML: %v", err)
	}

	// Iterate over vehicles
	doc.Find("ul.thumbnails.vehicles li").Each(func(index int, item *goquery.Selection) {
		// Extract the facility name
		facility := item.Find(".facility").Text()

		// Extract vehicle name and variant
		vehicleName := item.Find("h2 a").Text()
		vehicleVariant := item.Find("h2 span").Text()

		// Extract description
		description := item.Find(".details p").Text()

		// Extract year and mileage
		year := item.Find(".details div span").First().Text()
		mileage := item.Find(".details div span strong").Text()

		// Extract price
		price := item.Find(".price mark").Text()

		// Extract href
		href, _ := item.Find(".details h2 a").Attr("href")

		// Combine details to create a unique string
		vehicleDetails := fmt.Sprintf("%s-%s-%s-%s-%s-%s-%s", facility, vehicleName, vehicleVariant, description, year, mileage, price)
		vehicleHash := generateHash(vehicleDetails)

		if _, exists := existingHashes[vehicleHash]; !exists {
			newHashes[vehicleHash] = true

			// Load image of car with a new get url
			url = "https://www.volvocarretail.se" + href

			// Fetch the page
			log.Infof("Fetching vehicle URL: %s", url)
			response, err = http.Get(url)
			if err != nil {
				log.Fatalf("Failed to fetch URL %s: %v", url, err)
			}
			defer response.Body.Close()

			// Check if the response status is OK
			if response.StatusCode != http.StatusOK {
				log.Fatalf("Failed to fetch URL %s: status code %d", url, response.StatusCode)
			}

			// Parse the HTML
			doc2, err := html.Parse(response.Body)
			if err != nil {
				log.Fatalf("Failed to parse HTML: %v", err)
			}
			// Find and print the "image_src" link
			imageSrc := findImageSrc(doc2)
			//if imageSrc != "" {
			//	fmt.Printf("Image: %s\n\n", imageSrc)
			//} else {
			//	fmt.Println("image_src not found.")
			//}

			// Prepare Telegram message
			message := fmt.Sprintf("New Vehicle #%d:\n", index+1)
			message = message + fmt.Sprintf("  Facility: %s\n", facility)
			message = message + fmt.Sprintf("  Name: %s %s\n", vehicleName, vehicleVariant)
			message = message + fmt.Sprintf("  Description: %s\n", description)
			message = message + fmt.Sprintf("  Year: %s\n", year)
			message = message + fmt.Sprintf("  Mileage: %s mil\n", mileage)
			message = message + fmt.Sprintf("  Price: %s\n\n", price)
			message = message + fmt.Sprintf("  URL: https://www.volvocarretail.se%s\n", href)
			message = message + fmt.Sprintf("  Image: %s\n\n", imageSrc)

			// Send Telegram message
			sendMsg(tg, message)
		}

	})

	// Merge and save hashes
	for hash := range newHashes {
		existingHashes[hash] = true
	}
	saveHashes(existingHashes)
}

// Traverse the HTML nodes to find the <link> tag with rel="image_src"
func findImageSrc(n *html.Node) string {
	if n.Type == html.ElementNode && n.Data == "link" {
		var rel, href string
		for _, attr := range n.Attr {
			if attr.Key == "rel" && attr.Val == "image_src" {
				rel = attr.Val
			}
			if attr.Key == "href" {
				href = attr.Val
			}
		}
		if rel == "image_src" {
			return href
		}
	}

	// Search in child nodes
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if result := findImageSrc(c); result != "" {
			return result
		}
	}

	return ""
}

func sendMsg(t *telegram.Tele, message string) {
	t.SendM(message)
}
