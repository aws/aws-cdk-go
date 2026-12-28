package awsservicecatalog


// Provides connection details.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_servicecatalog as servicecatalog } from '@aws-cdk/cfn-property-mixins';
//   const connectionParametersProperty: servicecatalog.CfnCloudFormationProductPropsMixin.ConnectionParametersProperty = {
//     codeStar: {
//       artifactPath: 'artifactPath',
//       branch: 'branch',
//       connectionArn: 'connectionArn',
//       repository: 'repository',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-servicecatalog-cloudformationproduct-connectionparameters.html
//
type CfnCloudFormationProductPropsMixin_ConnectionParametersProperty struct {
	// Provides `ConnectionType` details.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-servicecatalog-cloudformationproduct-connectionparameters.html#cfn-servicecatalog-cloudformationproduct-connectionparameters-codestar
	//
	CodeStar interface{} `field:"optional" json:"codeStar" yaml:"codeStar"`
}

