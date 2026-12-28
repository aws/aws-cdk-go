package awsservicecatalog


// The subtype containing details about the Codestar connection `Type` .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_servicecatalog as servicecatalog } from '@aws-cdk/cfn-property-mixins';
//   const codeStarParametersProperty: servicecatalog.CfnCloudFormationProductPropsMixin.CodeStarParametersProperty = {
//     artifactPath: 'artifactPath',
//     branch: 'branch',
//     connectionArn: 'connectionArn',
//     repository: 'repository',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-servicecatalog-cloudformationproduct-codestarparameters.html
//
type CfnCloudFormationProductPropsMixin_CodeStarParametersProperty struct {
	// The absolute path wehre the artifact resides within the repo and branch, formatted as "folder/file.json.".
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-servicecatalog-cloudformationproduct-codestarparameters.html#cfn-servicecatalog-cloudformationproduct-codestarparameters-artifactpath
	//
	ArtifactPath *string `field:"optional" json:"artifactPath" yaml:"artifactPath"`
	// The specific branch where the artifact resides.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-servicecatalog-cloudformationproduct-codestarparameters.html#cfn-servicecatalog-cloudformationproduct-codestarparameters-branch
	//
	Branch *string `field:"optional" json:"branch" yaml:"branch"`
	// The CodeStar ARN, which is the connection between AWS Service Catalog and the external repository.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-servicecatalog-cloudformationproduct-codestarparameters.html#cfn-servicecatalog-cloudformationproduct-codestarparameters-connectionarn
	//
	ConnectionArn *string `field:"optional" json:"connectionArn" yaml:"connectionArn"`
	// The specific repository where the product’s artifact-to-be-synced resides, formatted as "Account/Repo.".
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-servicecatalog-cloudformationproduct-codestarparameters.html#cfn-servicecatalog-cloudformationproduct-codestarparameters-repository
	//
	Repository *string `field:"optional" json:"repository" yaml:"repository"`
}

