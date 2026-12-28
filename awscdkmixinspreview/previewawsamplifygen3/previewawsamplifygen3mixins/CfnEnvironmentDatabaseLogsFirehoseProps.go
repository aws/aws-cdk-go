package previewawsamplifygen3mixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as amplifygen3_mixins } from '@aws-cdk/mixins-preview/aws-amplifygen3';
//   const cfnEnvironmentDatabaseLogsFirehoseProps: amplifygen3_mixins.CfnEnvironmentDatabaseLogsFirehoseProps = {
//     outputFormat: amplifygen3_mixins.CfnEnvironmentDatabaseLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [amplifygen3_mixins.CfnEnvironmentDatabaseLogsRecordFields.TIMESTAMP],
//   };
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

