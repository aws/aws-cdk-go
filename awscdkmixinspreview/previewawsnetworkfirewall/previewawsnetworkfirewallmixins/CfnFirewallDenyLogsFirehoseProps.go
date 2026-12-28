package previewawsnetworkfirewallmixins


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { mixins as networkfirewall_mixins } from '@aws-cdk/mixins-preview/aws-networkfirewall';
//   const cfnFirewallDenyLogsFirehoseProps: networkfirewall_mixins.CfnFirewallDenyLogsFirehoseProps = {
//     outputFormat: networkfirewall_mixins.CfnFirewallDenyLogsOutputFormat.Firehose.PLAIN,
//     recordFields: [networkfirewall_mixins.CfnFirewallDenyLogsRecordFields.TIMESTAMP],
//   };
//
// Experimental.
type CfnFirewallDenyLogsFirehoseProps struct {
	// Format for log output, options are plain,json,raw.
	// Experimental.
	OutputFormat CfnFirewallDenyLogsOutputFormat_Firehose `field:"optional" json:"outputFormat" yaml:"outputFormat"`
	// Record fields that can be provided to a log delivery.
	// Experimental.
	RecordFields *[]CfnFirewallDenyLogsRecordFields `field:"optional" json:"recordFields" yaml:"recordFields"`
}

