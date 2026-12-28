package previewawsamplifygen3mixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as amplifygen3_mixins } from '@aws-cdk/mixins-preview/aws-amplifygen3';
//   const cfnEnvironmentBackendAccessLogsLogGroupProps: amplifygen3_mixins.CfnEnvironmentBackendAccessLogsLogGroupProps = {
//     outputFormat: amplifygen3_mixins.CfnEnvironmentBackendAccessLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [amplifygen3_mixins.CfnEnvironmentBackendAccessLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnEnvironmentBackendAccessLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnEnvironmentBackendAccessLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnEnvironmentBackendAccessLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

