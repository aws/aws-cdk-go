package awsserverlessrepo


// Properties for CfnApplicationPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_serverlessrepo as serverlessrepo } from '@aws-cdk/cfn-property-mixins';
//   const cfnApplicationMixinProps: serverlessrepo.CfnApplicationMixinProps = {
//     author: 'author',
//     description: 'description',
//     homePageUrl: 'homePageUrl',
//     labels: ['labels'],
//     licenseBody: 'licenseBody',
//     name: 'name',
//     readmeBody: 'readmeBody',
//     semanticVersion: 'semanticVersion',
//     sourceCodeUrl: 'sourceCodeUrl',
//     spdxLicenseId: 'spdxLicenseId',
//     templateBody: 'templateBody',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-serverlessrepo-application.html
//
type CfnApplicationMixinProps struct {
	// The name of the author publishing the app.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-serverlessrepo-application.html#cfn-serverlessrepo-application-author
	//
	Author *string `field:"optional" json:"author" yaml:"author"`
	// The description of the application.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-serverlessrepo-application.html#cfn-serverlessrepo-application-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
	// A URL with more information about the application.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-serverlessrepo-application.html#cfn-serverlessrepo-application-homepageurl
	//
	HomePageUrl *string `field:"optional" json:"homePageUrl" yaml:"homePageUrl"`
	// Labels to improve discovery of apps in search results.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-serverlessrepo-application.html#cfn-serverlessrepo-application-labels
	//
	Labels *[]*string `field:"optional" json:"labels" yaml:"labels"`
	// A local text file that contains the license of the app.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-serverlessrepo-application.html#cfn-serverlessrepo-application-licensebody
	//
	LicenseBody *string `field:"optional" json:"licenseBody" yaml:"licenseBody"`
	// The name of the application.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-serverlessrepo-application.html#cfn-serverlessrepo-application-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// A text readme file in Markdown language that contains a more detailed description of the application.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-serverlessrepo-application.html#cfn-serverlessrepo-application-readmebody
	//
	ReadmeBody *string `field:"optional" json:"readmeBody" yaml:"readmeBody"`
	// The semantic version of the application.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-serverlessrepo-application.html#cfn-serverlessrepo-application-semanticversion
	//
	SemanticVersion *string `field:"optional" json:"semanticVersion" yaml:"semanticVersion"`
	// A link to a public repository for the source code of your application.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-serverlessrepo-application.html#cfn-serverlessrepo-application-sourcecodeurl
	//
	SourceCodeUrl *string `field:"optional" json:"sourceCodeUrl" yaml:"sourceCodeUrl"`
	// A valid identifier from https://spdx.org/licenses/.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-serverlessrepo-application.html#cfn-serverlessrepo-application-spdxlicenseid
	//
	SpdxLicenseId *string `field:"optional" json:"spdxLicenseId" yaml:"spdxLicenseId"`
	// The local raw packaged AWS SAM template file of your application.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-serverlessrepo-application.html#cfn-serverlessrepo-application-templatebody
	//
	TemplateBody *string `field:"optional" json:"templateBody" yaml:"templateBody"`
}

