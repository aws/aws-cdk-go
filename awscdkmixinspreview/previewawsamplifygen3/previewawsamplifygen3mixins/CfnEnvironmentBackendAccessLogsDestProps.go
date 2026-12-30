package previewawsamplifygen3mixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkmixinspreview"
//
//   cfnEnvironmentBackendAccessLogsDestProps := &CfnEnvironmentBackendAccessLogsDestProps{
//   	RecordFields: &[]CfnEnvironmentBackendAccessLogsRecordFields{
//   		awscdkmixinspreview.Mixins.CfnEnvironmentBackendAccessLogsRecordFields_TIMESTAMP,
//   	},
//   }
//
// Experimental.
type CfnEnvironmentBackendAccessLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnEnvironmentBackendAccessLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

