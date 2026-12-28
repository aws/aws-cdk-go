package awssecurityagent


// AWS resource configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securityagent as securityagent } from '@aws-cdk/cfn-property-mixins';
//   const aWSResourcesProperty: securityagent.CfnAgentSpacePropsMixin.AWSResourcesProperty = {
//     iamRoles: ['iamRoles'],
//     lambdaFunctionArns: ['lambdaFunctionArns'],
//     logGroups: ['logGroups'],
//     s3Buckets: ['s3Buckets'],
//     secretArns: ['secretArns'],
//     vpcs: [{
//       securityGroupArns: ['securityGroupArns'],
//       subnetArns: ['subnetArns'],
//       vpcArn: 'vpcArn',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityagent-agentspace-awsresources.html
//
type CfnAgentSpacePropsMixin_AWSResourcesProperty struct {
	// IAM role ARNs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityagent-agentspace-awsresources.html#cfn-securityagent-agentspace-awsresources-iamroles
	//
	IamRoles *[]*string `field:"optional" json:"iamRoles" yaml:"iamRoles"`
	// Lambda function ARNs used to retrieve tester credentials for pentests.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityagent-agentspace-awsresources.html#cfn-securityagent-agentspace-awsresources-lambdafunctionarns
	//
	LambdaFunctionArns *[]*string `field:"optional" json:"lambdaFunctionArns" yaml:"lambdaFunctionArns"`
	// CloudWatch log group ARNs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityagent-agentspace-awsresources.html#cfn-securityagent-agentspace-awsresources-loggroups
	//
	LogGroups *[]*string `field:"optional" json:"logGroups" yaml:"logGroups"`
	// S3 bucket ARNs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityagent-agentspace-awsresources.html#cfn-securityagent-agentspace-awsresources-s3buckets
	//
	S3Buckets *[]*string `field:"optional" json:"s3Buckets" yaml:"s3Buckets"`
	// SecretsManager secret ARNs used to store tester credentials for pentests.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityagent-agentspace-awsresources.html#cfn-securityagent-agentspace-awsresources-secretarns
	//
	SecretArns *[]*string `field:"optional" json:"secretArns" yaml:"secretArns"`
	// VPC configurations.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-securityagent-agentspace-awsresources.html#cfn-securityagent-agentspace-awsresources-vpcs
	//
	Vpcs interface{} `field:"optional" json:"vpcs" yaml:"vpcs"`
}

