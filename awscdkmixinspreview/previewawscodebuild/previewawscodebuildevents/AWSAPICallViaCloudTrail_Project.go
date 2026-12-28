package previewawscodebuildevents


// Type definition for Project.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as codebuild_events } from '@aws-cdk/mixins-preview/aws-codebuild';
//   const project: codebuild_events.AWSAPICallViaCloudTrail.Project = {
//     arn: ['arn'],
//     artifacts: {
//       encryptionDisabled: ['encryptionDisabled'],
//       location: ['location'],
//       name: ['name'],
//       namespaceType: ['namespaceType'],
//       packaging: ['packaging'],
//       type: ['type'],
//     },
//     badge: {
//       badgeEnabled: ['badgeEnabled'],
//       badgeRequestUrl: ['badgeRequestUrl'],
//     },
//     cache: {
//       location: ['location'],
//       type: ['type'],
//     },
//     created: ['created'],
//     description: ['description'],
//     encryptionKey: ['encryptionKey'],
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
//     lastModified: ['lastModified'],
//     name: ['name'],
//     queuedTimeoutInMinutes: ['queuedTimeoutInMinutes'],
//     serviceRole: ['serviceRole'],
//     source: {
//       auth: {
//         type: ['type'],
//       },
//       buildspec: ['buildspec'],
//       gitCloneDepth: ['gitCloneDepth'],
//       gitSubmodulesConfig: {
//         fetchSubmodules: ['fetchSubmodules'],
//       },
//       insecureSsl: ['insecureSsl'],
//       location: ['location'],
//       reportBuildStatus: ['reportBuildStatus'],
//       type: ['type'],
//     },
//     sourceVersion: ['sourceVersion'],
//     tags: [{
//       key: ['key'],
//       value: ['value'],
//     }],
//     timeoutInMinutes: ['timeoutInMinutes'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_Project struct {
	// arn property.
	//
	// Specify an array of string values to match this event if the actual value of arn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Arn *[]*string `field:"optional" json:"arn" yaml:"arn"`
	// artifacts property.
	//
	// Specify an array of string values to match this event if the actual value of artifacts is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Artifacts *AWSAPICallViaCloudTrail_Artifacts1 `field:"optional" json:"artifacts" yaml:"artifacts"`
	// badge property.
	//
	// Specify an array of string values to match this event if the actual value of badge is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Badge *AWSAPICallViaCloudTrail_Badge `field:"optional" json:"badge" yaml:"badge"`
	// cache property.
	//
	// Specify an array of string values to match this event if the actual value of cache is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Cache *AWSAPICallViaCloudTrail_Cache `field:"optional" json:"cache" yaml:"cache"`
	// created property.
	//
	// Specify an array of string values to match this event if the actual value of created is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Created *[]*string `field:"optional" json:"created" yaml:"created"`
	// description property.
	//
	// Specify an array of string values to match this event if the actual value of description is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Description *[]*string `field:"optional" json:"description" yaml:"description"`
	// encryptionKey property.
	//
	// Specify an array of string values to match this event if the actual value of encryptionKey is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EncryptionKey *[]*string `field:"optional" json:"encryptionKey" yaml:"encryptionKey"`
	// environment property.
	//
	// Specify an array of string values to match this event if the actual value of environment is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Environment *AWSAPICallViaCloudTrail_Environment1 `field:"optional" json:"environment" yaml:"environment"`
	// lastModified property.
	//
	// Specify an array of string values to match this event if the actual value of lastModified is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LastModified *[]*string `field:"optional" json:"lastModified" yaml:"lastModified"`
	// name property.
	//
	// Specify an array of string values to match this event if the actual value of name is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Name *[]*string `field:"optional" json:"name" yaml:"name"`
	// queuedTimeoutInMinutes property.
	//
	// Specify an array of string values to match this event if the actual value of queuedTimeoutInMinutes is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	QueuedTimeoutInMinutes *[]*string `field:"optional" json:"queuedTimeoutInMinutes" yaml:"queuedTimeoutInMinutes"`
	// serviceRole property.
	//
	// Specify an array of string values to match this event if the actual value of serviceRole is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ServiceRole *[]*string `field:"optional" json:"serviceRole" yaml:"serviceRole"`
	// source property.
	//
	// Specify an array of string values to match this event if the actual value of source is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Source *AWSAPICallViaCloudTrail_Source1 `field:"optional" json:"source" yaml:"source"`
	// sourceVersion property.
	//
	// Specify an array of string values to match this event if the actual value of sourceVersion is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SourceVersion *[]*string `field:"optional" json:"sourceVersion" yaml:"sourceVersion"`
	// tags property.
	//
	// Specify an array of string values to match this event if the actual value of tags is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Tags *[]*AWSAPICallViaCloudTrail_ProjectItem `field:"optional" json:"tags" yaml:"tags"`
	// timeoutInMinutes property.
	//
	// Specify an array of string values to match this event if the actual value of timeoutInMinutes is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TimeoutInMinutes *[]*string `field:"optional" json:"timeoutInMinutes" yaml:"timeoutInMinutes"`
}

