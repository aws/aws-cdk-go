package previewawsnetworkfirewallmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as networkfirewall_mixins } from '@aws-cdk/mixins-preview/aws-networkfirewall';
//   const cfnFirewallAllowLogsLogGroupProps: networkfirewall_mixins.CfnFirewallAllowLogsLogGroupProps = {
//     outputFormat: networkfirewall_mixins.CfnFirewallAllowLogsOutputFormat.LogGroup.PLAIN,
//     recordFields: [networkfirewall_mixins.CfnFirewallAllowLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnFirewallAllowLogsLogGroupProps struct {
	// Format for log output, options are plain,json.
	// Experimental.
	OutputFormat CfnFirewallAllowLogsOutputFormat_LogGroup `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnFirewallAllowLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

