package previewawspcsmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as pcs_mixins } from '@aws-cdk/mixins-preview/aws-pcs';
//   const cfnClusterPcsJobcompLogsDestProps: pcs_mixins.CfnClusterPcsJobcompLogsDestProps = {
//     recordFields: [pcs_mixins.CfnClusterPcsJobcompLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnClusterPcsJobcompLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnClusterPcsJobcompLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

