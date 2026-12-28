package awsquicksight


// The parameters that are required to connect to a Trino data source.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const trinoParametersProperty: quicksight.CfnDataSourcePropsMixin.TrinoParametersProperty = {
//     catalog: 'catalog',
//     host: 'host',
//     port: 123,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-trinoparameters.html
//
type CfnDataSourcePropsMixin_TrinoParametersProperty struct {
	// The catalog name for the Trino data source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-trinoparameters.html#cfn-quicksight-datasource-trinoparameters-catalog
	//
	Catalog *string `field:"optional" json:"catalog" yaml:"catalog"`
	// The host name of the Trino data source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-trinoparameters.html#cfn-quicksight-datasource-trinoparameters-host
	//
	Host *string `field:"optional" json:"host" yaml:"host"`
	// The port for the Trino data source.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-datasource-trinoparameters.html#cfn-quicksight-datasource-trinoparameters-port
	//
	// Default: - 0.
	//
	Port *float64 `field:"optional" json:"port" yaml:"port"`
}

