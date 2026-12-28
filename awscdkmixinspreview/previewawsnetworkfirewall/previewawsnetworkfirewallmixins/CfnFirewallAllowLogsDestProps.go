package previewawsnetworkfirewallmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as networkfirewall_mixins } from '@aws-cdk/mixins-preview/aws-networkfirewall';
//   const cfnFirewallAllowLogsDestProps: networkfirewall_mixins.CfnFirewallAllowLogsDestProps = {
//     recordFields: [networkfirewall_mixins.CfnFirewallAllowLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnFirewallAllowLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnFirewallAllowLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

