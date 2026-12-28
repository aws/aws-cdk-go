package previewawscloudfrontmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as cloudfront_mixins } from '@aws-cdk/mixins-preview/aws-cloudfront';
//   const cfnDistributionConnectionLogsFirehoseProps: cloudfront_mixins.CfnDistributionConnectionLogsFirehoseProps = {
//     outputFormat: cloudfront_mixins.CfnDistributionConnectionLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [cloudfront_mixins.CfnDistributionConnectionLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnDistributionConnectionLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnDistributionConnectionLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnDistributionConnectionLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

