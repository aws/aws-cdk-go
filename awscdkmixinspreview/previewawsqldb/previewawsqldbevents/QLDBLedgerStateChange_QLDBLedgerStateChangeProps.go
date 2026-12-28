package previewawsqldbevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.qldb@QLDBLedgerStateChange event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as qldb_events } from '@aws-cdk/mixins-preview/aws-qldb';
//   const qLDBLedgerStateChangeProps: qldb_events.QLDBLedgerStateChange.QLDBLedgerStateChangeProps = {
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     ledgerName: ['ledgerName'],
//     state: ['state'],
//   };
//
// Experimental.
type QLDBLedgerStateChange_QLDBLedgerStateChangeProps struct {
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// ledgerName property.
	//
	// Specify an array of string values to match this event if the actual value of ledgerName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LedgerName *[]*string `field:"optional" json:"ledgerName" yaml:"ledgerName"`
	// state property.
	//
	// Specify an array of string values to match this event if the actual value of state is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	State *[]*string `field:"optional" json:"state" yaml:"state"`
}

