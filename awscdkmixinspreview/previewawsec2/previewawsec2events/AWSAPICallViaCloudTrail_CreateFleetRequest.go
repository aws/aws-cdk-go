package previewawsec2events


// Type definition for CreateFleetRequest.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ec2_events } from '@aws-cdk/mixins-preview/aws-ec2';
//
//   declare const overrides: any;
//   const createFleetRequest: ec2_events.AWSAPICallViaCloudTrail.CreateFleetRequest = {
//     clientToken: ['clientToken'],
//     existingInstances: {
//       availabilityZone: ['availabilityZone'],
//       count: ['count'],
//       instanceType: ['instanceType'],
//       marketOption: ['marketOption'],
//       operatingSystem: ['operatingSystem'],
//       tag: ['tag'],
//     },
//     launchTemplateConfigs: {
//       launchTemplateSpecification: {
//         launchTemplateId: ['launchTemplateId'],
//         version: ['version'],
//       },
//       overrides: [overrides],
//       tag: ['tag'],
//     },
//     onDemandOptions: {
//       allocationStrategy: ['allocationStrategy'],
//       instancePoolConstraintFilterDisabled: ['instancePoolConstraintFilterDisabled'],
//       maxInstanceCount: ['maxInstanceCount'],
//       maxTargetCapacity: ['maxTargetCapacity'],
//     },
//     spotOptions: {
//       allocationStrategy: ['allocationStrategy'],
//       instancePoolConstraintFilterDisabled: ['instancePoolConstraintFilterDisabled'],
//       instancePoolsToUseCount: ['instancePoolsToUseCount'],
//       maxInstanceCount: ['maxInstanceCount'],
//       maxTargetCapacity: ['maxTargetCapacity'],
//     },
//     tagSpecification: {
//       resourceType: ['resourceType'],
//       tag: {
//         key: ['key'],
//         tag: ['tag'],
//         value: ['value'],
//       },
//     },
//     targetCapacitySpecification: {
//       defaultTargetCapacityType: ['defaultTargetCapacityType'],
//       onDemandTargetCapacity: ['onDemandTargetCapacity'],
//       spotTargetCapacity: ['spotTargetCapacity'],
//       totalTargetCapacity: ['totalTargetCapacity'],
//     },
//     type: ['type'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_CreateFleetRequest struct {
	// ClientToken property.
	//
	// Specify an array of string values to match this event if the actual value of ClientToken is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ClientToken *[]*string `field:"optional" json:"clientToken" yaml:"clientToken"`
	// ExistingInstances property.
	//
	// Specify an array of string values to match this event if the actual value of ExistingInstances is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ExistingInstances *AWSAPICallViaCloudTrail_ExistingInstances `field:"optional" json:"existingInstances" yaml:"existingInstances"`
	// LaunchTemplateConfigs property.
	//
	// Specify an array of string values to match this event if the actual value of LaunchTemplateConfigs is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LaunchTemplateConfigs *AWSAPICallViaCloudTrail_LaunchTemplateConfigs `field:"optional" json:"launchTemplateConfigs" yaml:"launchTemplateConfigs"`
	// OnDemandOptions property.
	//
	// Specify an array of string values to match this event if the actual value of OnDemandOptions is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	OnDemandOptions *AWSAPICallViaCloudTrail_OnDemandOptions `field:"optional" json:"onDemandOptions" yaml:"onDemandOptions"`
	// SpotOptions property.
	//
	// Specify an array of string values to match this event if the actual value of SpotOptions is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SpotOptions *AWSAPICallViaCloudTrail_SpotOptions `field:"optional" json:"spotOptions" yaml:"spotOptions"`
	// TagSpecification property.
	//
	// Specify an array of string values to match this event if the actual value of TagSpecification is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TagSpecification *AWSAPICallViaCloudTrail_TagSpecification `field:"optional" json:"tagSpecification" yaml:"tagSpecification"`
	// TargetCapacitySpecification property.
	//
	// Specify an array of string values to match this event if the actual value of TargetCapacitySpecification is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TargetCapacitySpecification *AWSAPICallViaCloudTrail_TargetCapacitySpecification `field:"optional" json:"targetCapacitySpecification" yaml:"targetCapacitySpecification"`
	// Type property.
	//
	// Specify an array of string values to match this event if the actual value of Type is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Type *[]*string `field:"optional" json:"type" yaml:"type"`
}

