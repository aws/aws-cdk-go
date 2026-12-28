package previewawsec2mixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as ec2_mixins } from '@aws-cdk/mixins-preview/aws-ec2';
//   const cfnRouteServerPeerEventLogsDestProps: ec2_mixins.CfnRouteServerPeerEventLogsDestProps = {
//     recordFields: [ec2_mixins.CfnRouteServerPeerEventLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnRouteServerPeerEventLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnRouteServerPeerEventLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

