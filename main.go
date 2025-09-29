package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"runtime"
	"time"

	"github.com/chromedp/chromedp"
)

// sendNotification sends a cross-platform desktop notification
func sendNotification(title, message string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "darwin": // macOS
		cmd = exec.Command("osascript", "-e", fmt.Sprintf("display notification \"%s\" with title \"%s\"", message, title))
	case "linux":
		cmd = exec.Command("notify-send", title, message)
	case "windows":
		cmd = exec.Command("msg", "*", fmt.Sprintf("%s: %s", title, message))
	default:
		return fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}

	return cmd.Run()
}

func main() {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
	)

	url := "https://shop.amul.com/en/product/"
	pincode := "641032"
	product := "amul-kool-protein-milkshake-or-vanilla-180-ml-or-pack-of-30"

	args := os.Args

	if len(args) > 1 {
		product = args[1]
	}

	if len(args) > 2 {
		pincode = args[2]
	}

	url += product

	fmt.Println("url : " + url)
	fmt.Println("pincode : " + pincode)

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	var disabledAttr string

	err := chromedp.Run(ctx,
		chromedp.Navigate(url),

		chromedp.WaitVisible(`#search`, chromedp.ByID),

		chromedp.Focus(`#search`),
		chromedp.SetValue(`#search`, pincode, chromedp.ByID),

		chromedp.WaitVisible(`//p[contains(@class, "item-name") and contains(text(), "`+pincode+`")]`, chromedp.BySearch),
		chromedp.Click(`//p[contains(@class, "item-name") and contains(text(), "`+pincode+`")]`, chromedp.BySearch),

		chromedp.WaitVisible(`//a[contains(text(), "Add to Cart")]`, chromedp.BySearch),

		chromedp.AttributeValue(
			`//a[contains(text(), "Add to Cart")]`,
			"disabled",
			&disabledAttr,
			nil,
		),
	)

	if err != nil {
		log.Fatal(err)
	}

	if disabledAttr != "true" {
		fmt.Printf("[%s] Stock AVAILABLE for %s at %s\n", time.Now().Format("2006-01-02 15:04:05"), product, pincode)
		logMessage := fmt.Sprintf("[%s] Stock AVAILABLE for %s at %s\n", time.Now().Format("2006-01-02 15:04:05"), product, pincode)
		if f, err := os.OpenFile("/tmp/amul-stock.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644); err == nil {
			f.WriteString(logMessage)
			f.Close()
		}

		if err := sendNotification("Amul Stock Check", "Stock available for "+product+" at "+pincode); err != nil {
			log.Printf("Failed to send notification: %v", err)
		}

	} else {
		logMessage := fmt.Sprintf("[%s] Stock NOT AVAILABLE for %s at %s\n", time.Now().Format("2006-01-02 15:04:05"), product, pincode)
		if f, err := os.OpenFile("/tmp/amul-stock.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644); err == nil {
			f.WriteString(logMessage)
			f.Close()
		}
	}

}
