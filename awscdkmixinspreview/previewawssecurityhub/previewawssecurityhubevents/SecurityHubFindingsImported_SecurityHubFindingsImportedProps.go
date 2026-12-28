package previewawssecurityhubevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.securityhub@SecurityHubFindingsImported event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as securityhub_events } from '@aws-cdk/mixins-preview/aws-securityhub';
//   const securityHubFindingsImportedProps: securityhub_events.SecurityHubFindingsImported.SecurityHubFindingsImportedProps = {
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     findings: ['findings'],
//   };
//
// Experimental.
type SecurityHubFindingsImported_SecurityHubFindingsImportedProps struct {
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// findings property.
	//
	// Specify an array of string values to match this event if the actual value of findings is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Findings *[]*string `field:"optional" json:"findings" yaml:"findings"`
}

