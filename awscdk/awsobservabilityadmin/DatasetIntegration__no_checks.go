//go:build no_runtime_type_checking

package awsobservabilityadmin

// Building without runtime type checking enabled, so all the below just return nil

func (d *jsiiProxy_DatasetIntegration) validateAddToRolePolicyParameters(statement awsiam.PolicyStatement) error {
	return nil
}

func (d *jsiiProxy_DatasetIntegration) validateApplyCrossStackReferenceStrengthParameters(strength awscdk.ReferenceStrength) error {
	return nil
}

func (d *jsiiProxy_DatasetIntegration) validateApplyRemovalPolicyParameters(policy awscdk.RemovalPolicy) error {
	return nil
}

func (d *jsiiProxy_DatasetIntegration) validateGetResourceArnAttributeParameters(arnAttr *string, arnComponents *awscdk.ArnComponents) error {
	return nil
}

func (d *jsiiProxy_DatasetIntegration) validateGetResourceNameAttributeParameters(nameAttr *string) error {
	return nil
}

func validateDatasetIntegration_ExecutionRolePrincipalParameters(scope constructs.Construct) error {
	return nil
}

func validateDatasetIntegration_FromDatasetIntegrationArnParameters(scope constructs.Construct, id *string, datasetIntegrationArn *string) error {
	return nil
}

func validateDatasetIntegration_FromDatasetIntegrationAttributesParameters(scope constructs.Construct, id *string, attrs *DatasetIntegrationAttributes) error {
	return nil
}

func validateDatasetIntegration_IsConstructParameters(x interface{}) error {
	return nil
}

func validateDatasetIntegration_IsOwnedResourceParameters(construct constructs.IConstruct) error {
	return nil
}

func validateDatasetIntegration_IsResourceParameters(construct constructs.IConstruct) error {
	return nil
}

func validateNewDatasetIntegrationParameters(scope constructs.Construct, id *string, props *DatasetIntegrationProps) error {
	return nil
}

