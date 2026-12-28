package awsworkspacesinstances


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_workspacesinstances as workspacesinstances } from '@aws-cdk/cfn-property-mixins';
//   const iamInstanceProfileSpecificationProperty: workspacesinstances.CfnWorkspaceInstancePropsMixin.IamInstanceProfileSpecificationProperty = {
//     arn: 'arn',
//     name: 'name',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspacesinstances-workspaceinstance-iaminstanceprofilespecification.html
//
type CfnWorkspaceInstancePropsMixin_IamInstanceProfileSpecificationProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspacesinstances-workspaceinstance-iaminstanceprofilespecification.html#cfn-workspacesinstances-workspaceinstance-iaminstanceprofilespecification-arn
	//
	Arn *string `field:"optional" json:"arn" yaml:"arn"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspacesinstances-workspaceinstance-iaminstanceprofilespecification.html#cfn-workspacesinstances-workspaceinstance-iaminstanceprofilespecification-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
}

