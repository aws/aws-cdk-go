package previewawslogsmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkmixinspreview"
//
//   cfnLogGroupInsightsQueryLogsLogGroupProps := &CfnLogGroupInsightsQueryLogsLogGroupProps{
//   	OutputFormat: awscdkmixinspreview.Mixins.CfnLogGroupInsightsQueryLogsOutputFormat.LogGroup_PLAIN,
//   	RecordFields: &[]CfnLogGroupInsightsQueryLogsRecordFields{
//   		awscdkmixinspreview.*Mixins.CfnLogGroupInsightsQueryLogsRecordFields_TIMESTAMP,
//   	},
//   }
//
// Experimental.
type CfnLogGroupInsightsQueryLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnLogGroupInsightsQueryLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnLogGroupInsightsQueryLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

