package previewawslogs

import (
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawskms"
)

// Props for S3LogsDelivery.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkmixinspreview"
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   var keyRef IKeyRef
//
//   s3LogsDeliveryProps := &S3LogsDeliveryProps{
//   	EncryptionKey: keyRef,
//   	MandatoryFields: &[]*string{
//   		jsii.String("mandatoryFields"),
//   	},
//   	OutputFormat: jsii.String("outputFormat"),
//   	PermissionsVersion: awscdkmixinspreview.Aws_logs.S3LogsDeliveryPermissionsVersion_V1,
//   	ProvidedFields: &[]*string{
//   		jsii.String("providedFields"),
//   	},
//   }
//
// Experimental.
type S3LogsDeliveryProps struct {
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
	// The KMS key that is used to encrypt the bucket used for log delivery.
	//
	// Grants permissions required for log delivery when provided. Does not change
	// the bucket's encryption configuration.
	// Default: - No encryption key is configured.
	//
	// Experimental.
	EncryptionKey interfacesawskms.IKeyRef `field:"optional" json:"encryptionKey" yaml:"encryptionKey"`
	// The permissions version ('V1' or 'V2') to be used for this delivery.
	//
	// Depends on how Vended Logs are implemented for the source resource.
	// Almost all source resources that can use this Mixin will use V2 permissions.
	// Default: S3LogsDeliveryPermissionsVersion.V2
	//
	// Experimental.
	PermissionsVersion S3LogsDeliveryPermissionsVersion `field:"optional" json:"permissionsVersion" yaml:"permissionsVersion"`
}

