package previewawsnetworkfirewallmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as networkfirewall_mixins } from '@aws-cdk/mixins-preview/aws-networkfirewall';
//   const cfnFirewallAlertLogsDestProps: networkfirewall_mixins.CfnFirewallAlertLogsDestProps = {
//     recordFields: [networkfirewall_mixins.CfnFirewallAlertLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnFirewallAlertLogsDestProps struct {
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnFirewallAlertLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

