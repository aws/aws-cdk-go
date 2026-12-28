package previewawsroute53recoveryreadinessevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.route53recoveryreadiness@Route53ApplicationRecoveryControllerReadinessCheckStatusChange event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as route53recoveryreadiness_events } from '@aws-cdk/mixins-preview/aws-route53recoveryreadiness';
//   const route53ApplicationRecoveryControllerReadinessCheckStatusChangeProps: route53recoveryreadiness_events.Route53ApplicationRecoveryControllerReadinessCheckStatusChange.Route53ApplicationRecoveryControllerReadinessCheckStatusChangeProps = {
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     newState: {
//       readinessStatus: ['readinessStatus'],
//     },
//     previousState: {
//       readinessStatus: ['readinessStatus'],
//     },
//     readinessCheckName: ['readinessCheckName'],
//   };
//
// Experimental.
type Route53ApplicationRecoveryControllerReadinessCheckStatusChange_Route53ApplicationRecoveryControllerReadinessCheckStatusChangeProps struct {
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// new-state property.
	//
	// Specify an array of string values to match this event if the actual value of new-state is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	NewState *Route53ApplicationRecoveryControllerReadinessCheckStatusChange_State `field:"optional" json:"newState" yaml:"newState"`
	// previous-state property.
	//
	// Specify an array of string values to match this event if the actual value of previous-state is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	PreviousState *Route53ApplicationRecoveryControllerReadinessCheckStatusChange_State `field:"optional" json:"previousState" yaml:"previousState"`
	// readiness-check-name property.
	//
	// Specify an array of string values to match this event if the actual value of readiness-check-name is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Filter with the ReadinessCheck reference.
	//
	// Experimental.
	ReadinessCheckName *[]*string `field:"optional" json:"readinessCheckName" yaml:"readinessCheckName"`
}

