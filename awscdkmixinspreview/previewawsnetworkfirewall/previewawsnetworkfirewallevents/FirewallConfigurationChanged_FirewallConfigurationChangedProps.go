package previewawsnetworkfirewallevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.networkfirewall@FirewallConfigurationChanged event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as networkfirewall_events } from '@aws-cdk/mixins-preview/aws-networkfirewall';
//   const firewallConfigurationChangedProps: networkfirewall_events.FirewallConfigurationChanged.FirewallConfigurationChangedProps = {
//     data: [{
//       availabilityZone: ['availabilityZone'],
//       configurationResourceArn: ['configurationResourceArn'],
//       currentConfigurationSyncStatus: ['currentConfigurationSyncStatus'],
//       currentConfigurationUpdateToken: ['currentConfigurationUpdateToken'],
//       previousConfigurationSyncStatus: ['previousConfigurationSyncStatus'],
//       previousConfigurationUpdateToken: ['previousConfigurationUpdateToken'],
//     }],
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     metadata: {
//       stateChangeId: ['stateChangeId'],
//     },
//     version: ['version'],
//   };
//
// Experimental.
type FirewallConfigurationChanged_FirewallConfigurationChangedProps struct {
	// data property.
	//
	// Specify an array of string values to match this event if the actual value of data is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Data *[]*FirewallConfigurationChanged_DataItem `field:"optional" json:"data" yaml:"data"`
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// metadata property.
	//
	// Specify an array of string values to match this event if the actual value of metadata is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Metadata *FirewallConfigurationChanged_Metadata `field:"optional" json:"metadata" yaml:"metadata"`
	// version property.
	//
	// Specify an array of string values to match this event if the actual value of version is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Version *[]*string `field:"optional" json:"version" yaml:"version"`
}

