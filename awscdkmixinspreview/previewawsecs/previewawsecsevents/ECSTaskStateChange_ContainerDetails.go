package previewawsecsevents


// Type definition for ContainerDetails.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ecs_events } from '@aws-cdk/mixins-preview/aws-ecs';
//   const containerDetails: ecs_events.ECSTaskStateChange.ContainerDetails = {
//     containerArn: ['containerArn'],
//     cpu: ['cpu'],
//     exitCode: ['exitCode'],
//     gpuIds: ['gpuIds'],
//     image: ['image'],
//     imageDigest: ['imageDigest'],
//     lastStatus: ['lastStatus'],
//     memory: ['memory'],
//     memoryReservation: ['memoryReservation'],
//     name: ['name'],
//     networkBindings: [{
//       bindIp: ['bindIp'],
//       containerPort: ['containerPort'],
//       hostPort: ['hostPort'],
//       protocol: ['protocol'],
//     }],
//     networkInterfaces: [{
//       attachmentId: ['attachmentId'],
//       ipv6Address: ['ipv6Address'],
//       privateIpv4Address: ['privateIpv4Address'],
//     }],
//     reason: ['reason'],
//     runtimeId: ['runtimeId'],
//     taskArn: ['taskArn'],
//   };
//
// Experimental.
type ECSTaskStateChange_ContainerDetails struct {
	// containerArn property.
	//
	// Specify an array of string values to match this event if the actual value of containerArn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ContainerArn *[]*string `field:"optional" json:"containerArn" yaml:"containerArn"`
	// cpu property.
	//
	// Specify an array of string values to match this event if the actual value of cpu is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Cpu *[]*string `field:"optional" json:"cpu" yaml:"cpu"`
	// exitCode property.
	//
	// Specify an array of string values to match this event if the actual value of exitCode is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ExitCode *[]*string `field:"optional" json:"exitCode" yaml:"exitCode"`
	// gpuIds property.
	//
	// Specify an array of string values to match this event if the actual value of gpuIds is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	GpuIds *[]*string `field:"optional" json:"gpuIds" yaml:"gpuIds"`
	// image property.
	//
	// Specify an array of string values to match this event if the actual value of image is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Image *[]*string `field:"optional" json:"image" yaml:"image"`
	// imageDigest property.
	//
	// Specify an array of string values to match this event if the actual value of imageDigest is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ImageDigest *[]*string `field:"optional" json:"imageDigest" yaml:"imageDigest"`
	// lastStatus property.
	//
	// Specify an array of string values to match this event if the actual value of lastStatus is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LastStatus *[]*string `field:"optional" json:"lastStatus" yaml:"lastStatus"`
	// memory property.
	//
	// Specify an array of string values to match this event if the actual value of memory is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Memory *[]*string `field:"optional" json:"memory" yaml:"memory"`
	// memoryReservation property.
	//
	// Specify an array of string values to match this event if the actual value of memoryReservation is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	MemoryReservation *[]*string `field:"optional" json:"memoryReservation" yaml:"memoryReservation"`
	// name property.
	//
	// Specify an array of string values to match this event if the actual value of name is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Name *[]*string `field:"optional" json:"name" yaml:"name"`
	// networkBindings property.
	//
	// Specify an array of string values to match this event if the actual value of networkBindings is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	NetworkBindings *[]*ECSTaskStateChange_NetworkBindingDetails `field:"optional" json:"networkBindings" yaml:"networkBindings"`
	// networkInterfaces property.
	//
	// Specify an array of string values to match this event if the actual value of networkInterfaces is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	NetworkInterfaces *[]*ECSTaskStateChange_NetworkInterfaceDetails `field:"optional" json:"networkInterfaces" yaml:"networkInterfaces"`
	// reason property.
	//
	// Specify an array of string values to match this event if the actual value of reason is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Reason *[]*string `field:"optional" json:"reason" yaml:"reason"`
	// runtimeId property.
	//
	// Specify an array of string values to match this event if the actual value of runtimeId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RuntimeId *[]*string `field:"optional" json:"runtimeId" yaml:"runtimeId"`
	// taskArn property.
	//
	// Specify an array of string values to match this event if the actual value of taskArn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TaskArn *[]*string `field:"optional" json:"taskArn" yaml:"taskArn"`
}

