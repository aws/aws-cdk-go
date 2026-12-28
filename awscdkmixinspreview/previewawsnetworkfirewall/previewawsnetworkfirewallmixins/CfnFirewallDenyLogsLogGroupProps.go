package previewawsnetworkfirewallmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as networkfirewall_mixins } from '@aws-cdk/mixins-preview/aws-networkfirewall';
//   const cfnFirewallDenyLogsLogGroupProps: networkfirewall_mixins.CfnFirewallDenyLogsLogGroupProps = {
//     outputFormat: networkfirewall_mixins.CfnFirewallDenyLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [networkfirewall_mixins.CfnFirewallDenyLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnFirewallDenyLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnFirewallDenyLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnFirewallDenyLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

