package previewawsec2events


// Type definition for CpuOptions.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ec2_events } from '@aws-cdk/mixins-preview/aws-ec2';
//   const cpuOptions: ec2_events.AWSAPICallViaCloudTrail.CpuOptions = {
//     coreCount: ['coreCount'],
//     threadsPerCore: ['threadsPerCore'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_CpuOptions struct {
	// coreCount property.
	//
	// Specify an array of string values to match this event if the actual value of coreCount is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CoreCount *[]*string `field:"optional" json:"coreCount" yaml:"coreCount"`
	// threadsPerCore property.
	//
	// Specify an array of string values to match this event if the actual value of threadsPerCore is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ThreadsPerCore *[]*string `field:"optional" json:"threadsPerCore" yaml:"threadsPerCore"`
}

