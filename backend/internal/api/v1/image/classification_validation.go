package image

import "encoding/json"

// ValidateClassificationResult accepts only a result that parses into the image
// classification contract with a known category.
func ValidateClassificationResult(result json.RawMessage) error {
	_, err := parseAIClassificationResponse(string(result))
	return err
}
