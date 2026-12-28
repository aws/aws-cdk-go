package previewawscloudfrontmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as cloudfront_mixins } from '@aws-cdk/mixins-preview/aws-cloudfront';
//   const cfnDistributionAccessLogsLogGroupProps: cloudfront_mixins.CfnDistributionAccessLogsLogGroupProps = {
//     outputFormat: cloudfront_mixins.CfnDistributionAccessLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [cloudfront_mixins.CfnDistributionAccessLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnDistributionAccessLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnDistributionAccessLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnDistributionAccessLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

