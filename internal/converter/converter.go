package converter

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"
)

// Converter interface for HTML to Markdown conversion
type Converter interface {
	Convert(html string) (string, error)
}

// DefaultConverter implements Converter using goquery
type DefaultConverter struct{}

// NewConverter creates a new DefaultConverter
func NewConverter() *DefaultConverter {
	return &DefaultConverter{}
}

// Convert converts HTML to Markdown
func (c *DefaultConverter) Convert(html string) (string, error) {
	if html == "" {
		return "", nil
	}

	doc, err := goquery.NewDocumentFromReader(bytes.NewReader([]byte(html)))
	if err != nil {
		return "", err
	}

	return c.convertSelection(doc.Selection), nil
}

func (c *DefaultConverter) convertSelection(s *goquery.Selection) string {
	// Get the HTML of the selection and process it
	html, _ := s.Html()
	return c.processHtml(html)
}

func (c *DefaultConverter) processHtml(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return html
	}

	var sb strings.Builder
	c.walk(doc.Selection, &sb)
	return sb.String()
}

func (c *DefaultConverter) walk(s *goquery.Selection, sb *strings.Builder) {
	s.Nodes = s.Nodes
	for _, node := range s.Nodes {
		c.walkNode(node, sb)
	}
}

func (c *DefaultConverter) walkNode(node *html.Node, sb *strings.Builder) {
	switch node.Type {
	case html.TextNode:
		text := strings.TrimSpace(node.Data)
		if text != "" {
			if sb.Len() > 0 && !strings.HasSuffix(sb.String(), " ") && !strings.HasSuffix(sb.String(), "\n") {
				if !strings.HasPrefix(text, ".") {
					sb.WriteString(" ")
				}
			}
			sb.WriteString(text)
		}
	case html.DocumentNode:
		// DocumentNode - process children
		c.renderChildren(node, sb)
	case html.ElementNode:
		c.renderElement(node, sb)
	}
}

func (c *DefaultConverter) renderElement(node *html.Node, sb *strings.Builder) {
	switch node.Data {
	case "h1":
		sb.WriteString("# ")
		c.renderChildrenInline(node, sb)
		sb.WriteString("\n\n")
	case "h2":
		sb.WriteString("## ")
		c.renderChildrenInline(node, sb)
		sb.WriteString("\n\n")
	case "h3":
		sb.WriteString("### ")
		c.renderChildrenInline(node, sb)
		sb.WriteString("\n\n")
	case "h4":
		sb.WriteString("#### ")
		c.renderChildrenInline(node, sb)
		sb.WriteString("\n\n")
	case "h5":
		sb.WriteString("##### ")
		c.renderChildrenInline(node, sb)
		sb.WriteString("\n\n")
	case "h6":
		sb.WriteString("###### ")
		c.renderChildrenInline(node, sb)
		sb.WriteString("\n\n")
	case "p":
		c.renderChildrenInline(node, sb)
		sb.WriteString("\n\n")
	case "br":
		sb.WriteString("\n")
	case "hr":
		sb.WriteString("---\n\n")
	case "a":
		text := getTextContent(node)
		href := getAttr(node, "href")
		if href != "" && text != "" {
			sb.WriteString("[")
			sb.WriteString(text)
			sb.WriteString("](")
			sb.WriteString(href)
			sb.WriteString(")")
		} else if text != "" {
			sb.WriteString(text)
		}
	case "img":
		alt := getAttr(node, "alt")
		src := getAttr(node, "src")
		if src != "" {
			if alt != "" {
				fmt.Fprintf(sb, "![%s](%s)", alt, src)
			} else {
				fmt.Fprintf(sb, "![](%s)", src)
			}
		}
	case "code":
		text := getTextContent(node)
		if text != "" {
			sb.WriteString("`")
			sb.WriteString(text)
			sb.WriteString("`")
		}
	case "pre":
		text := getTextContent(node)
		sb.WriteString("```\n")
		sb.WriteString(text)
		sb.WriteString("\n```\n\n")
	case "strong", "b":
		sb.WriteString("**")
		c.renderChildrenInline(node, sb)
		sb.WriteString("**")
	case "em", "i":
		sb.WriteString("*")
		c.renderChildrenInline(node, sb)
		sb.WriteString("*")
	case "ul":
		c.renderList(node, sb, "-")
	case "ol":
		c.renderList(node, sb, "1.")
	case "blockquote":
		sb.WriteString("> ")
		c.renderChildrenInline(node, sb)
		sb.WriteString("\n\n")
	case "div", "span":
		c.renderChildren(node, sb)
		if node.Data == "div" {
			sb.WriteString("\n")
		}
	case "script", "style":
		// Skip
	default:
		c.renderChildren(node, sb)
	}
}

func (c *DefaultConverter) renderChildren(node *html.Node, sb *strings.Builder) {
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		c.walkNode(child, sb)
	}
}

// renderChildrenInline renders children without adding spaces - for inline elements
func (c *DefaultConverter) renderChildrenInline(node *html.Node, sb *strings.Builder) {
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if child.Type == html.TextNode {
			text := strings.TrimSpace(child.Data)
			if text != "" {
				sb.WriteString(text)
			}
		} else if child.Type == html.ElementNode {
			c.renderElement(child, sb)
		}
	}
}

func (c *DefaultConverter) renderList(node *html.Node, sb *strings.Builder, marker string) {
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if child.Type == html.ElementNode && child.Data == "li" {
			sb.WriteString(marker)
			sb.WriteString(" ")
			text := strings.TrimSpace(getTextContent(child))
			sb.WriteString(text)
			sb.WriteString("\n")
		}
	}
	sb.WriteString("\n")
}

func getTextContent(node *html.Node) string {
	var sb strings.Builder
	for child := node.FirstChild; child != nil; child = child.NextSibling {
		if child.Type == html.TextNode {
			sb.WriteString(child.Data)
		} else if child.Type == html.ElementNode {
			sb.WriteString(getTextContent(child))
		}
	}
	return strings.TrimSpace(sb.String())
}

func getAttr(node *html.Node, attr string) string {
	for _, a := range node.Attr {
		if a.Key == attr {
			return a.Val
		}
	}
	return ""
}
