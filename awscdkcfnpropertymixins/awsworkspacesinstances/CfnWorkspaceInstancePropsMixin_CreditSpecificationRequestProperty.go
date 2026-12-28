package awsworkspacesinstances


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_workspacesinstances as workspacesinstances } from '@aws-cdk/cfn-property-mixins';
//   const creditSpecificationRequestProperty: workspacesinstances.CfnWorkspaceInstancePropsMixin.CreditSpecificationRequestProperty = {
//     cpuCredits: 'cpuCredits',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspacesinstances-workspaceinstance-creditspecificationrequest.html
//
type CfnWorkspaceInstancePropsMixin_CreditSpecificationRequestProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspacesinstances-workspaceinstance-creditspecificationrequest.html#cfn-workspacesinstances-workspaceinstance-creditspecificationrequest-cpucredits
	//
	CpuCredits *string `field:"optional" json:"cpuCredits" yaml:"cpuCredits"`
}

