package previewawslogsmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkmixinspreview"
//
//   cfnLogGroupInsightsQueryLogsFirehoseProps := &CfnLogGroupInsightsQueryLogsFirehoseProps{
//   	OutputFormat: awscdkmixinspreview.Mixins.CfnLogGroupInsightsQueryLogsOutputFormat.Firehose_PLAIN,
//   	RecordFields: &[]CfnLogGroupInsightsQueryLogsRecordFields{
//   		awscdkmixinspreview.*Mixins.CfnLogGroupInsightsQueryLogsRecordFields_TIMESTAMP,
//   	},
//   }
//
// Experimental.
type CfnLogGroupInsightsQueryLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnLogGroupInsightsQueryLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnLogGroupInsightsQueryLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

