package awssagemaker


// A Git repository that SageMaker AI automatically displays to users for cloning in the JupyterServer application.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const codeRepositoryProperty: sagemaker.CfnUserProfilePropsMixin.CodeRepositoryProperty = {
//     repositoryUrl: 'repositoryUrl',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-userprofile-coderepository.html
//
type CfnUserProfilePropsMixin_CodeRepositoryProperty struct {
	// The URL of the Git repository.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-userprofile-coderepository.html#cfn-sagemaker-userprofile-coderepository-repositoryurl
	//
	RepositoryUrl *string `field:"optional" json:"repositoryUrl" yaml:"repositoryUrl"`
}

