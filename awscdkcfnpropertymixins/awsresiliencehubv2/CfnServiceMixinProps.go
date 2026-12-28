package awsresiliencehubv2

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnServicePropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_resiliencehubv2 as resiliencehubv2 } from '@aws-cdk/cfn-property-mixins';
//   const cfnServiceMixinProps: resiliencehubv2.CfnServiceMixinProps = {
//     assertions: [{
//       text: 'text',
//     }],
//     associatedSystems: [{
//       systemArn: 'systemArn',
//       userJourneyIds: ['userJourneyIds'],
//     }],
//     dependencyDiscovery: 'dependencyDiscovery',
//     description: 'description',
//     devOpsAgentConfiguration: {
//       agentSpaceArn: 'agentSpaceArn',
//     },
//     inputSources: [{
//       resourceConfiguration: {
//         cfnStackArn: 'cfnStackArn',
//         designFileS3Url: 'designFileS3Url',
//         eks: {
//           clusterArn: 'clusterArn',
//           labelSelector: {
//             matchExpressions: [{
//               key: 'key',
//               operator: 'operator',
//               values: ['values'],
//             }],
//             matchLabels: {
//               matchLabelsKey: 'matchLabels',
//             },
//           },
//           namespaces: ['namespaces'],
//         },
//         resourceTags: [{
//           key: 'key',
//           values: ['values'],
//         }],
//         tfStateFileUrl: 'tfStateFileUrl',
//       },
//     }],
//     kmsKeyId: 'kmsKeyId',
//     name: 'name',
//     permissionModel: {
//       crossAccountRoleArns: [{
//         crossAccountRoleArn: 'crossAccountRoleArn',
//         externalId: 'externalId',
//       }],
//       invokerRoleName: 'invokerRoleName',
//     },
//     policyArn: 'policyArn',
//     regions: ['regions'],
//     reportConfiguration: {
//       reportOutput: [{
//         s3: {
//           bucketOwner: 'bucketOwner',
//           bucketPath: 'bucketPath',
//         },
//       }],
//     },
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-resiliencehubv2-service.html
//
type CfnServiceMixinProps struct {
	// Assertions associated with this service.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-resiliencehubv2-service.html#cfn-resiliencehubv2-service-assertions
	//
	Assertions interface{} `field:"optional" json:"assertions" yaml:"assertions"`
	// Systems associated with this service.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-resiliencehubv2-service.html#cfn-resiliencehubv2-service-associatedsystems
	//
	AssociatedSystems interface{} `field:"optional" json:"associatedSystems" yaml:"associatedSystems"`
	// Dependency discovery state.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-resiliencehubv2-service.html#cfn-resiliencehubv2-service-dependencydiscovery
	//
	DependencyDiscovery *string `field:"optional" json:"dependencyDiscovery" yaml:"dependencyDiscovery"`
	// The description of the service.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-resiliencehubv2-service.html#cfn-resiliencehubv2-service-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// Links the service to an AWS DevOps Agent Agent Space.
	//
	// Provide AgentSpaceArn to connect the service; omit this property to leave an existing link unchanged. The DevOps Agent integration is governed by the service's resilience policy and operates in analysis-only mode.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-resiliencehubv2-service.html#cfn-resiliencehubv2-service-devopsagentconfiguration
	//
	DevOpsAgentConfiguration interface{} `field:"optional" json:"devOpsAgentConfiguration" yaml:"devOpsAgentConfiguration"`
	// Input sources for this service.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-resiliencehubv2-service.html#cfn-resiliencehubv2-service-inputsources
	//
	InputSources interface{} `field:"optional" json:"inputSources" yaml:"inputSources"`
	// The KMS key ID for encrypting service data.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-resiliencehubv2-service.html#cfn-resiliencehubv2-service-kmskeyid
	//
	KmsKeyId *string `field:"optional" json:"kmsKeyId" yaml:"kmsKeyId"`
	// The name of the service.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-resiliencehubv2-service.html#cfn-resiliencehubv2-service-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-resiliencehubv2-service.html#cfn-resiliencehubv2-service-permissionmodel
	//
	PermissionModel interface{} `field:"optional" json:"permissionModel" yaml:"permissionModel"`
	// The ARN of the resilience policy to associate.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-resiliencehubv2-service.html#cfn-resiliencehubv2-service-policyarn
	//
	PolicyArn *string `field:"optional" json:"policyArn" yaml:"policyArn"`
	// AWS regions for the service.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-resiliencehubv2-service.html#cfn-resiliencehubv2-service-regions
	//
	Regions *[]*string `field:"optional" json:"regions" yaml:"regions"`
	// Configuration for automatic report generation on a Service.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-resiliencehubv2-service.html#cfn-resiliencehubv2-service-reportconfiguration
	//
	ReportConfiguration interface{} `field:"optional" json:"reportConfiguration" yaml:"reportConfiguration"`
	// Tags assigned to the service.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-resiliencehubv2-service.html#cfn-resiliencehubv2-service-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

