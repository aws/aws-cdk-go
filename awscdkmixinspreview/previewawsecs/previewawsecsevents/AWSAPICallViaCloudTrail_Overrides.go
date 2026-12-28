package previewawsecsevents


// Type definition for Overrides.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ecs_events } from '@aws-cdk/mixins-preview/aws-ecs';
//
//   declare const environment: any;
//   declare const resourceRequirements: any;
//   const overrides: ecs_events.AWSAPICallViaCloudTrail.Overrides = {
//     containerOverrides: [{
//       command: ['command'],
//       cpu: ['cpu'],
//       environment: [environment],
//       memory: ['memory'],
//       name: ['name'],
//       resourceRequirements: [resourceRequirements],
//     }],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_Overrides struct {
	// containerOverrides property.
	//
	// Specify an array of string values to match this event if the actual value of containerOverrides is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ContainerOverrides *[]*AWSAPICallViaCloudTrail_OverridesItem `field:"optional" json:"containerOverrides" yaml:"containerOverrides"`
}

