package previewawslogsmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkmixinspreview"
//
//   cfnLogGroupInsightsQueryLogsDestProps := &CfnLogGroupInsightsQueryLogsDestProps{
//   	RecordFields: &[]CfnLogGroupInsightsQueryLogsRecordFields{
//   		awscdkmixinspreview.Mixins.CfnLogGroupInsightsQueryLogsRecordFields_TIMESTAMP,
//   	},
//   }
//
// Experimental.
type CfnLogGroupInsightsQueryLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnLogGroupInsightsQueryLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

