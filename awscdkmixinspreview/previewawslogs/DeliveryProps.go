package previewawslogs


// Props for Log Deliveries.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkmixinspreview"
//
//   deliveryProps := &DeliveryProps{
//   	MandatoryFields: &[]*string{
//   		jsii.String("mandatoryFields"),
//   	},
//   	OutputFormat: jsii.String("outputFormat"),
//   	ProvidedFields: &[]*string{
//   		jsii.String("providedFields"),
//   	},
//   }
//
// Experimental.
type DeliveryProps struct {
	// Any recordFields that are mandatory to be included in a log delivery of a certain log type These will be included whether fields were specified to be included or not.
	// Default: - log type has no mandatory fields.
	//
	// Experimental.
	MandatoryFields *[]*string `field:"optional" json:"mandatoryFields" yaml:"mandatoryFields"`
	// RecordFields the user wants to include in log delivery (mandatory fields will always be included).
	// Default: - no fields are provided to perform log delivery, if this log type has mandatory fields
	// they will be included in the log delivery.
	//
	// Experimental.
	ProvidedFields *[]*string `field:"optional" json:"providedFields" yaml:"providedFields"`
	// Format of the logs that are sent to the delivery destination specified.
	// Default: - undefined, use whatever default the delivery destination specifies.
	//
	// Experimental.
	OutputFormat *string `field:"optional" json:"outputFormat" yaml:"outputFormat"`
}

