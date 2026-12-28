package previewawscodebuildevents


// Type definition for Additional-information.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as codebuild_events } from '@aws-cdk/mixins-preview/aws-codebuild';
//   const additionalInformation: codebuild_events.CodeBuildBuildStateChange.AdditionalInformation = {
//     artifact: {
//       location: ['location'],
//       md5Sum: ['md5Sum'],
//       sha256Sum: ['sha256Sum'],
//     },
//     buildComplete: ['buildComplete'],
//     buildStartTime: ['buildStartTime'],
//     cache: {
//       location: ['location'],
//       type: ['type'],
//     },
//     environment: {
//       computeType: ['computeType'],
//       environmentVariables: [{
//         name: ['name'],
//         type: ['type'],
//         value: ['value'],
//       }],
//       image: ['image'],
//       imagePullCredentialsType: ['imagePullCredentialsType'],
//       privilegedMode: ['privilegedMode'],
//       type: ['type'],
//     },
//     initiator: ['initiator'],
//     logs: {
//       deepLink: ['deepLink'],
//       groupName: ['groupName'],
//       streamName: ['streamName'],
//     },
//     networkInterface: {
//       eniId: ['eniId'],
//       subnetId: ['subnetId'],
//     },
//     phases: [{
//       durationInSeconds: ['durationInSeconds'],
//       endTime: ['endTime'],
//       phaseContext: ['phaseContext'],
//       phaseStatus: ['phaseStatus'],
//       phaseType: ['phaseType'],
//       startTime: ['startTime'],
//     }],
//     queuedTimeoutInMinutes: ['queuedTimeoutInMinutes'],
//     source: {
//       auth: {
//         resource: ['resource'],
//         type: ['type'],
//       },
//       buildspec: ['buildspec'],
//       location: ['location'],
//       type: ['type'],
//     },
//     sourceVersion: ['sourceVersion'],
//     timeoutInMinutes: ['timeoutInMinutes'],
//     vpcConfig: {
//       securityGroupIds: ['securityGroupIds'],
//       subnets: [{
//         buildFleetAz: ['buildFleetAz'],
//         customerAz: ['customerAz'],
//         subnetId: ['subnetId'],
//       }],
//       vpcId: ['vpcId'],
//     },
//   };
//
// Experimental.
type CodeBuildBuildStateChange_AdditionalInformation struct {
	// artifact property.
	//
	// Specify an array of string values to match this event if the actual value of artifact is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Artifact *CodeBuildBuildStateChange_Artifact `field:"optional" json:"artifact" yaml:"artifact"`
	// build-complete property.
	//
	// Specify an array of string values to match this event if the actual value of build-complete is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	BuildComplete *[]*string `field:"optional" json:"buildComplete" yaml:"buildComplete"`
	// build-start-time property.
	//
	// Specify an array of string values to match this event if the actual value of build-start-time is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	BuildStartTime *[]*string `field:"optional" json:"buildStartTime" yaml:"buildStartTime"`
	// cache property.
	//
	// Specify an array of string values to match this event if the actual value of cache is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Cache *CodeBuildBuildStateChange_Cache `field:"optional" json:"cache" yaml:"cache"`
	// environment property.
	//
	// Specify an array of string values to match this event if the actual value of environment is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Environment *CodeBuildBuildStateChange_Environment `field:"optional" json:"environment" yaml:"environment"`
	// initiator property.
	//
	// Specify an array of string values to match this event if the actual value of initiator is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Initiator *[]*string `field:"optional" json:"initiator" yaml:"initiator"`
	// logs property.
	//
	// Specify an array of string values to match this event if the actual value of logs is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Logs *CodeBuildBuildStateChange_Logs `field:"optional" json:"logs" yaml:"logs"`
	// network-interface property.
	//
	// Specify an array of string values to match this event if the actual value of network-interface is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	NetworkInterface *CodeBuildBuildStateChange_NetworkInterface `field:"optional" json:"networkInterface" yaml:"networkInterface"`
	// phases property.
	//
	// Specify an array of string values to match this event if the actual value of phases is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Phases *[]*CodeBuildBuildStateChange_AdditionalInformationItem `field:"optional" json:"phases" yaml:"phases"`
	// queued-timeout-in-minutes property.
	//
	// Specify an array of string values to match this event if the actual value of queued-timeout-in-minutes is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	QueuedTimeoutInMinutes *[]*string `field:"optional" json:"queuedTimeoutInMinutes" yaml:"queuedTimeoutInMinutes"`
	// source property.
	//
	// Specify an array of string values to match this event if the actual value of source is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Source *CodeBuildBuildStateChange_Source `field:"optional" json:"source" yaml:"source"`
	// source-version property.
	//
	// Specify an array of string values to match this event if the actual value of source-version is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SourceVersion *[]*string `field:"optional" json:"sourceVersion" yaml:"sourceVersion"`
	// timeout-in-minutes property.
	//
	// Specify an array of string values to match this event if the actual value of timeout-in-minutes is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TimeoutInMinutes *[]*string `field:"optional" json:"timeoutInMinutes" yaml:"timeoutInMinutes"`
	// vpc-config property.
	//
	// Specify an array of string values to match this event if the actual value of vpc-config is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	VpcConfig *CodeBuildBuildStateChange_VpcConfig `field:"optional" json:"vpcConfig" yaml:"vpcConfig"`
}

