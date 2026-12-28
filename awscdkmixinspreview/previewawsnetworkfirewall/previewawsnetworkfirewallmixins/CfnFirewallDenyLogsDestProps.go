package previewawsnetworkfirewallmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as networkfirewall_mixins } from '@aws-cdk/mixins-preview/aws-networkfirewall';
//   const cfnFirewallDenyLogsDestProps: networkfirewall_mixins.CfnFirewallDenyLogsDestProps = {
//     recordFields: [networkfirewall_mixins.CfnFirewallDenyLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnFirewallDenyLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnFirewallDenyLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

