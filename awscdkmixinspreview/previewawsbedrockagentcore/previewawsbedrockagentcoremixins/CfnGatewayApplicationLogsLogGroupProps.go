package previewawsbedrockagentcoremixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkmixinspreview"
//
//   cfnGatewayApplicationLogsLogGroupProps := &CfnGatewayApplicationLogsLogGroupProps{
//   	OutputFormat: awscdkmixinspreview.Mixins.CfnGatewayApplicationLogsOutputFormat.LogGroup_PLAIN,
//   	RecordFields: &[]CfnGatewayApplicationLogsRecordFields{
//   		awscdkmixinspreview.*Mixins.CfnGatewayApplicationLogsRecordFields_TIMESTAMP,
//   	},
//   }
//
// Experimental.
type CfnGatewayApplicationLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnGatewayApplicationLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnGatewayApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

