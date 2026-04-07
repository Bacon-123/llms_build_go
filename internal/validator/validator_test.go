package validator

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValidator_Valid(t *testing.T) {
	content := `# Title

> Description

## Documentation
- [Link](https://example.com)
`

	v := NewValidator(content)
	assert.True(t, v.Validate())
	assert.Empty(t, v.Errors())
}

func TestValidator_MissingH1(t *testing.T) {
	v := NewValidator(`No title here`)
	assert.False(t, v.Validate())
	assert.Contains(t, v.Errors()[0], "H1")
}

func TestValidator_MultipleH1(t *testing.T) {
	content := `# Title 1

# Title 2
`
	v := NewValidator(content)
	assert.False(t, v.Validate())
	assert.Contains(t, v.Errors()[0], "Multiple H1")
}

func TestValidator_LongTitle(t *testing.T) {
	v := NewValidator("# " + makeLongString(100))
	assert.False(t, v.Validate())
	assert.Contains(t, v.Errors()[0], "too long")
}

func TestValidator_LongDescription(t *testing.T) {
	v := NewValidator("# Title\n\n> " + makeLongString(300))
	assert.False(t, v.Validate())
	assert.Contains(t, v.Errors()[0], "Description")
}

func TestValidator_NonHTTPS(t *testing.T) {
	content := `# Title

## Documentation
- [Link](http://example.com)
`
	v := NewValidator(content)
	assert.False(t, v.Validate())
	assert.Contains(t, v.Errors()[0], "HTTPS")
}

func TestValidator_EmptyLinkText(t *testing.T) {
	content := `# Title

## Documentation
- [](https://example.com)
`
	v := NewValidator(content)
	assert.False(t, v.Validate())
}

func TestValidator_EmptyLinkURL(t *testing.T) {
	content := `# Title

## Documentation
- [Link]()
`
	v := NewValidator(content)
	assert.False(t, v.Validate())
}

func TestValidator_FileTooLarge(t *testing.T) {
	// Create content larger than 50KB
	content := "# Title\n\n> Description\n\n"
	for i := 0; i < 10000; i++ {
		content += "## Section " + string(rune(i)) + "\n\n- [Link](https://example.com/" + string(rune(i)) + "): Description\n"
	}

	v := NewValidator(content)
	assert.False(t, v.Validate())
}

func TestValidator_ValidListItem(t *testing.T) {
	content := `# Title

## Documentation
- [Link](https://example.com): Description here
`
	v := NewValidator(content)
	assert.True(t, v.Validate())
}

func TestValidator_ValidListItemWithoutDescription(t *testing.T) {
	content := `# Title

## Documentation
- [Link](https://example.com)
`
	v := NewValidator(content)
	assert.True(t, v.Validate())
}

func TestValidate_Function(t *testing.T) {
	content := `# Title

> Description

## Documentation
- [Link](https://example.com)
`
	assert.True(t, Validate(content))
}

func TestValidator_ValidWithMetadata(t *testing.T) {
	content := `# Title

> Description

## Documentation
- [Link](https://example.com): Description (priority:high, tokens:100)
`
	v := NewValidator(content)
	assert.True(t, v.Validate())
}

func TestValidator_InvalidListFormat(t *testing.T) {
	// Invalid: missing closing paren
	content := `# Title

## Documentation
- [Link](https://example.com
`
	v := NewValidator(content)
	assert.False(t, v.Validate())
}

func makeLongString(n int) string {
	result := ""
	for i := 0; i < n; i++ {
		result += "a"
	}
	return result
}
