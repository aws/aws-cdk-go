package previewawscloudfrontmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as cloudfront_mixins } from '@aws-cdk/mixins-preview/aws-cloudfront';
//   const cfnDistributionAccessLogsDestProps: cloudfront_mixins.CfnDistributionAccessLogsDestProps = {
//     recordFields: [cloudfront_mixins.CfnDistributionAccessLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnDistributionAccessLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnDistributionAccessLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

