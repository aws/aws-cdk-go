package previewawsqbusinessmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as qbusiness_mixins } from '@aws-cdk/mixins-preview/aws-qbusiness';
//   const cfnApplicationEventLogsLogGroupProps: qbusiness_mixins.CfnApplicationEventLogsLogGroupProps = {
//     outputFormat: qbusiness_mixins.CfnApplicationEventLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [qbusiness_mixins.CfnApplicationEventLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnApplicationEventLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnApplicationEventLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnApplicationEventLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

