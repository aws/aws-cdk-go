package previewawscloudfrontmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as cloudfront_mixins } from '@aws-cdk/mixins-preview/aws-cloudfront';
//   const cfnDistributionConnectionLogsDestProps: cloudfront_mixins.CfnDistributionConnectionLogsDestProps = {
//     recordFields: [cloudfront_mixins.CfnDistributionConnectionLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnDistributionConnectionLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnDistributionConnectionLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

