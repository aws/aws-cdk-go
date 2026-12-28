package previewawseksmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as eks_mixins } from '@aws-cdk/mixins-preview/aws-eks';
//   const cfnClusterAutoModeIpamLogsDestProps: eks_mixins.CfnClusterAutoModeIpamLogsDestProps = {
//     recordFields: [eks_mixins.CfnClusterAutoModeIpamLogsRecordFields.LEVEL],
//   };
//
// Experimental.
type CfnClusterAutoModeIpamLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnClusterAutoModeIpamLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

