package previewawsamplifygen3mixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as amplifygen3_mixins } from '@aws-cdk/mixins-preview/aws-amplifygen3';
//   const cfnEnvironmentDatabaseLogsLogGroupProps: amplifygen3_mixins.CfnEnvironmentDatabaseLogsLogGroupProps = {
//     outputFormat: amplifygen3_mixins.CfnEnvironmentDatabaseLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [amplifygen3_mixins.CfnEnvironmentDatabaseLogsRecordFields.TIMESTAMP],
//   };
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

