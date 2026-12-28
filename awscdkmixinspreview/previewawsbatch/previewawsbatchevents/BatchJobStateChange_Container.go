package previewawsbatchevents


// Type definition for Container.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as batch_events } from '@aws-cdk/mixins-preview/aws-batch';
//   const container: batch_events.BatchJobStateChange.Container = {
//     command: ['command'],
//     containerInstanceArn: ['containerInstanceArn'],
//     environment: [{
//       name: ['name'],
//       value: ['value'],
//     }],
//     exitCode: ['exitCode'],
//     image: ['image'],
//     logStreamName: ['logStreamName'],
//     memory: ['memory'],
//     mountPoints: [{
//       containerPath: ['containerPath'],
//       readOnly: ['readOnly'],
//       sourceVolume: ['sourceVolume'],
//     }],
//     networkInterfaces: [{
//       attachmentId: ['attachmentId'],
//       ipv6Address: ['ipv6Address'],
//       privateIpv4Address: ['privateIpv4Address'],
//     }],
//     resourceRequirements: [{
//       type: ['type'],
//       value: ['value'],
//     }],
//     taskArn: ['taskArn'],
//     ulimits: [{
//       hardLimit: ['hardLimit'],
//       name: ['name'],
//       softLimit: ['softLimit'],
//     }],
//     vcpus: ['vcpus'],
//     volumes: [{
//       host: {
//         sourcePath: ['sourcePath'],
//       },
//       name: ['name'],
//     }],
//   };
//
// Experimental.
type BatchJobStateChange_Container struct {
	// command property.
	//
	// Specify an array of string values to match this event if the actual value of command is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Command *[]*string `field:"optional" json:"command" yaml:"command"`
	// containerInstanceArn property.
	//
	// Specify an array of string values to match this event if the actual value of containerInstanceArn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ContainerInstanceArn *[]*string `field:"optional" json:"containerInstanceArn" yaml:"containerInstanceArn"`
	// environment property.
	//
	// Specify an array of string values to match this event if the actual value of environment is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Environment *[]*BatchJobStateChange_ContainerItem `field:"optional" json:"environment" yaml:"environment"`
	// exitCode property.
	//
	// Specify an array of string values to match this event if the actual value of exitCode is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ExitCode *[]*string `field:"optional" json:"exitCode" yaml:"exitCode"`
	// image property.
	//
	// Specify an array of string values to match this event if the actual value of image is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Image *[]*string `field:"optional" json:"image" yaml:"image"`
	// logStreamName property.
	//
	// Specify an array of string values to match this event if the actual value of logStreamName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LogStreamName *[]*string `field:"optional" json:"logStreamName" yaml:"logStreamName"`
	// memory property.
	//
	// Specify an array of string values to match this event if the actual value of memory is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Memory *[]*string `field:"optional" json:"memory" yaml:"memory"`
	// mountPoints property.
	//
	// Specify an array of string values to match this event if the actual value of mountPoints is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	MountPoints *[]*BatchJobStateChange_MountPoint `field:"optional" json:"mountPoints" yaml:"mountPoints"`
	// networkInterfaces property.
	//
	// Specify an array of string values to match this event if the actual value of networkInterfaces is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	NetworkInterfaces *[]*BatchJobStateChange_NetworkInterface `field:"optional" json:"networkInterfaces" yaml:"networkInterfaces"`
	// resourceRequirements property.
	//
	// Specify an array of string values to match this event if the actual value of resourceRequirements is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ResourceRequirements *[]*BatchJobStateChange_ResourceRequirement `field:"optional" json:"resourceRequirements" yaml:"resourceRequirements"`
	// taskArn property.
	//
	// Specify an array of string values to match this event if the actual value of taskArn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TaskArn *[]*string `field:"optional" json:"taskArn" yaml:"taskArn"`
	// ulimits property.
	//
	// Specify an array of string values to match this event if the actual value of ulimits is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Ulimits *[]*BatchJobStateChange_ULimit `field:"optional" json:"ulimits" yaml:"ulimits"`
	// vcpus property.
	//
	// Specify an array of string values to match this event if the actual value of vcpus is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Vcpus *[]*string `field:"optional" json:"vcpus" yaml:"vcpus"`
	// volumes property.
	//
	// Specify an array of string values to match this event if the actual value of volumes is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Volumes *[]*BatchJobStateChange_Volumes `field:"optional" json:"volumes" yaml:"volumes"`
}

