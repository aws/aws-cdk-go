package awsssm

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnCloudConnectorPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ssm as ssm } from '@aws-cdk/cfn-property-mixins';
//   const cfnCloudConnectorMixinProps: ssm.CfnCloudConnectorMixinProps = {
//     configConnectorArn: 'configConnectorArn',
//     configuration: {
//       azureConfiguration: {
//         applicationDisplayName: 'applicationDisplayName',
//         applicationId: 'applicationId',
//         targets: {
//           subscriptions: [{
//             displayName: 'displayName',
//             id: 'id',
//           }],
//         },
//         tenantDisplayName: 'tenantDisplayName',
//         tenantId: 'tenantId',
//       },
//       gcpConfiguration: {
//         organizationId: 'organizationId',
//         serviceAccountEmail: 'serviceAccountEmail',
//         targets: {
//           projects: [{
//             projectDisplayName: 'projectDisplayName',
//             projectId: 'projectId',
//           }],
//         },
//         workloadIdentityPoolProvider: 'workloadIdentityPoolProvider',
//       },
//     },
//     description: 'description',
//     displayName: 'displayName',
//     roleArn: 'roleArn',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssm-cloudconnector.html
//
type CfnCloudConnectorMixinProps struct {
	// The ARN of the AWS Config connector.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssm-cloudconnector.html#cfn-ssm-cloudconnector-configconnectorarn
	//
	ConfigConnectorArn *string `field:"optional" json:"configConnectorArn" yaml:"configConnectorArn"`
	// The configuration for the cloud connector.
	//
	// Exactly one of AzureConfiguration or GcpConfiguration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssm-cloudconnector.html#cfn-ssm-cloudconnector-configuration
	//
	Configuration interface{} `field:"optional" json:"configuration" yaml:"configuration"`
	// The description of the cloud connector.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssm-cloudconnector.html#cfn-ssm-cloudconnector-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// The display name of the cloud connector.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssm-cloudconnector.html#cfn-ssm-cloudconnector-displayname
	//
	DisplayName *string `field:"optional" json:"displayName" yaml:"displayName"`
	// The IAM role ARN used by the cloud connector.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssm-cloudconnector.html#cfn-ssm-cloudconnector-rolearn
	//
	RoleArn *string `field:"optional" json:"roleArn" yaml:"roleArn"`
	// Tags to apply to the cloud connector.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssm-cloudconnector.html#cfn-ssm-cloudconnector-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

