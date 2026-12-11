package previewawsamplifygen3mixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkmixinspreview"
//
//   cfnEnvironmentDatabaseLogsLogGroupProps := &CfnEnvironmentDatabaseLogsLogGroupProps{
//   	OutputFormat: awscdkmixinspreview.Mixins.CfnEnvironmentDatabaseLogsOutputFormat.LogGroup_PLAIN,
//   	RecordFields: &[]CfnEnvironmentDatabaseLogsRecordFields{
//   		awscdkmixinspreview.*Mixins.CfnEnvironmentDatabaseLogsRecordFields_TIMESTAMP,
//   	},
//   }
//
// Experimental.
type CfnEnvironmentDatabaseLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnEnvironmentDatabaseLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnEnvironmentDatabaseLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

