package previewawsrtbfabricmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as rtbfabric_mixins } from '@aws-cdk/mixins-preview/aws-rtbfabric';
//   const cfnLinkApplicationLogsDestProps: rtbfabric_mixins.CfnLinkApplicationLogsDestProps = {
//     recordFields: [rtbfabric_mixins.CfnLinkApplicationLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnLinkApplicationLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnLinkApplicationLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

