package previewawsqbusinessmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as qbusiness_mixins } from '@aws-cdk/mixins-preview/aws-qbusiness';
//   const cfnApplicationEventLogsFirehoseProps: qbusiness_mixins.CfnApplicationEventLogsFirehoseProps = {
//     outputFormat: qbusiness_mixins.CfnApplicationEventLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [qbusiness_mixins.CfnApplicationEventLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnApplicationEventLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnApplicationEventLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnApplicationEventLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

