package previewawsecsevents


// Type definition for RequestParametersItem_1.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ecs_events } from '@aws-cdk/mixins-preview/aws-ecs';
//
//   declare const networkBindings: any;
//   const requestParametersItem1: ecs_events.AWSAPICallViaCloudTrail.RequestParametersItem1 = {
//     containerName: ['containerName'],
//     exitCode: ['exitCode'],
//     networkBindings: [networkBindings],
//     status: ['status'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_RequestParametersItem1 struct {
	// containerName property.
	//
	// Specify an array of string values to match this event if the actual value of containerName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ContainerName *[]*string `field:"optional" json:"containerName" yaml:"containerName"`
	// exitCode property.
	//
	// Specify an array of string values to match this event if the actual value of exitCode is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ExitCode *[]*string `field:"optional" json:"exitCode" yaml:"exitCode"`
	// networkBindings property.
	//
	// Specify an array of string values to match this event if the actual value of networkBindings is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	NetworkBindings *[]interface{} `field:"optional" json:"networkBindings" yaml:"networkBindings"`
	// status property.
	//
	// Specify an array of string values to match this event if the actual value of status is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Status *[]*string `field:"optional" json:"status" yaml:"status"`
}

