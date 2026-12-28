package awssagemaker


// Information about the user who created or modified a SageMaker resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const userContextProperty: sagemaker.CfnModelCardPropsMixin.UserContextProperty = {
//     domainId: 'domainId',
//     userProfileArn: 'userProfileArn',
//     userProfileName: 'userProfileName',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelcard-usercontext.html
//
type CfnModelCardPropsMixin_UserContextProperty struct {
	// The domain associated with the user.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelcard-usercontext.html#cfn-sagemaker-modelcard-usercontext-domainid
	//
	// Default: - "UnsetValue".
	//
	DomainId *string `field:"optional" json:"domainId" yaml:"domainId"`
	// The Amazon Resource Name (ARN) of the user's profile.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelcard-usercontext.html#cfn-sagemaker-modelcard-usercontext-userprofilearn
	//
	// Default: - "UnsetValue".
	//
	UserProfileArn *string `field:"optional" json:"userProfileArn" yaml:"userProfileArn"`
	// The name of the user's profile.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelcard-usercontext.html#cfn-sagemaker-modelcard-usercontext-userprofilename
	//
	// Default: - "UnsetValue".
	//
	UserProfileName *string `field:"optional" json:"userProfileName" yaml:"userProfileName"`
}

