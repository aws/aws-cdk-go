package awssecurityagent

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnAgentSpacePropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityagent as securityagent } from '@aws-cdk/cfn-property-mixins';
//   const cfnAgentSpaceMixinProps: securityagent.CfnAgentSpaceMixinProps = {
//     awsResources: {
//       iamRoles: ['iamRoles'],
//       lambdaFunctionArns: ['lambdaFunctionArns'],
//       logGroups: ['logGroups'],
//       s3Buckets: ['s3Buckets'],
//       secretArns: ['secretArns'],
//       vpcs: [{
//         securityGroupArns: ['securityGroupArns'],
//         subnetArns: ['subnetArns'],
//         vpcArn: 'vpcArn',
//       }],
//     },
//     codeReviewSettings: {
//       controlsScanning: false,
//       generalPurposeScanning: false,
//     },
//     description: 'description',
//     integratedResources: [{
//       integration: 'integration',
//     }],
//     kmsKeyId: 'kmsKeyId',
//     name: 'name',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     targetDomainIds: ['targetDomainIds'],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityagent-agentspace.html
//
type CfnAgentSpaceMixinProps struct {
	// AWS resource configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityagent-agentspace.html#cfn-securityagent-agentspace-awsresources
	//
	AwsResources interface{} `field:"optional" json:"awsResources" yaml:"awsResources"`
	// Details of code review settings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityagent-agentspace.html#cfn-securityagent-agentspace-codereviewsettings
	//
	CodeReviewSettings interface{} `field:"optional" json:"codeReviewSettings" yaml:"codeReviewSettings"`
	// Description of the agent space.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityagent-agentspace.html#cfn-securityagent-agentspace-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// Integrated Resources configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityagent-agentspace.html#cfn-securityagent-agentspace-integratedresources
	//
	IntegratedResources interface{} `field:"optional" json:"integratedResources" yaml:"integratedResources"`
	// Identifier of the KMS key used to encrypt data.
	//
	// Can be a key ID, key ARN, alias name, or alias ARN. If not specified, an AWS managed key is used.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityagent-agentspace.html#cfn-securityagent-agentspace-kmskeyid
	//
	KmsKeyId *string `field:"optional" json:"kmsKeyId" yaml:"kmsKeyId"`
	// Name of the agent space.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityagent-agentspace.html#cfn-securityagent-agentspace-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// Tags for the agent space.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityagent-agentspace.html#cfn-securityagent-agentspace-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// List of target domain identifiers registered with the agent space.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securityagent-agentspace.html#cfn-securityagent-agentspace-targetdomainids
	//
	TargetDomainIds *[]*string `field:"optional" json:"targetDomainIds" yaml:"targetDomainIds"`
}

