package previewawsamplifygen3mixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkmixinspreview"
//
//   cfnEnvironmentDatabaseLogsFirehoseProps := &CfnEnvironmentDatabaseLogsFirehoseProps{
//   	OutputFormat: awscdkmixinspreview.Mixins.CfnEnvironmentDatabaseLogsOutputFormat.Firehose_PLAIN,
//   	RecordFields: &[]CfnEnvironmentDatabaseLogsRecordFields{
//   		awscdkmixinspreview.*Mixins.CfnEnvironmentDatabaseLogsRecordFields_TIMESTAMP,
//   	},
//   }
//
// Experimental.
type CfnEnvironmentDatabaseLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnEnvironmentDatabaseLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnEnvironmentDatabaseLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

