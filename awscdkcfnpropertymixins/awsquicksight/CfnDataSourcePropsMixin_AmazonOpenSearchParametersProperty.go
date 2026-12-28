package awsquicksight


// The parameters for OpenSearch.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const amazonOpenSearchParametersProperty: quicksight.CfnDataSourcePropsMixin.AmazonOpenSearchParametersProperty = {
//     domain: 'domain',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-amazonopensearchparameters.html
//
type CfnDataSourcePropsMixin_AmazonOpenSearchParametersProperty struct {
	// The OpenSearch domain.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-amazonopensearchparameters.html#cfn-quicksight-datasource-amazonopensearchparameters-domain
	//
	Domain *string `field:"optional" json:"domain" yaml:"domain"`
}

