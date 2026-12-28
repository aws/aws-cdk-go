package awssupportapp


// Properties for CfnAccountAliasPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_supportapp as supportapp } from '@aws-cdk/cfn-property-mixins';
//   const cfnAccountAliasMixinProps: supportapp.CfnAccountAliasMixinProps = {
//     accountAlias: 'accountAlias',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-supportapp-accountalias.html
//
type CfnAccountAliasMixinProps struct {
	// An alias or short name for an AWS account .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-supportapp-accountalias.html#cfn-supportapp-accountalias-accountalias
	//
	AccountAlias *string `field:"optional" json:"accountAlias" yaml:"accountAlias"`
}

