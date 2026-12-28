package previewawseksmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as eks_mixins } from '@aws-cdk/mixins-preview/aws-eks';
//   const cfnClusterAutoModeBlockStorageLogsDestProps: eks_mixins.CfnClusterAutoModeBlockStorageLogsDestProps = {
//     recordFields: [eks_mixins.CfnClusterAutoModeBlockStorageLogsRecordFields.LEVEL],
//   };
//
// Experimental.
type CfnClusterAutoModeBlockStorageLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnClusterAutoModeBlockStorageLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

